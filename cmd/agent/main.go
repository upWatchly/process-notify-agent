package main

import (
	"context"
	"flag"
	"os"
	"os/signal"
	"process-notify-agent/internal/sink"
	"process-notify-agent/internal/watcher"
	"syscall"

	log "github.com/sirupsen/logrus"
)

func main() {
	botToken := os.Getenv("BOT_TOKEN")
	chatID := os.Getenv("CHAT_ID")
	var (
		sources   string
		eventFilt string
	)
	flag.StringVar(&sources, "sources", "docker", "event source (docker)")
	flag.StringVar(&eventFilt, "filter", "start,die,restart,health_status", "comma‑separated docker events to forward")
	flag.Parse()

	if botToken == "" || chatID == "" {
		log.Fatal("BOT_TOKEN and CHAT_ID must be set")
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	c := make(chan os.Signal, 2)
	signal.Notify(c, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-c
		cancel()
	}()

	events := make(chan watcher.Event, 100)

	w, err := watcher.Factory(sources, eventFilt)
	if err != nil {
		log.Fatal(err)
	}
	go func() {
		if err := w.Run(ctx, events); err != nil && ctx.Err() == nil {
			log.Fatalf("Docker watcher stopped: %v", err)
		}
	}()

	ts := sink.NewTelegramSink(botToken, chatID)

	for {
		select {
		case <-ctx.Done():
			log.Info("shutdown")
			return
		case ev := <-events:
			ts.Send(ev)
		}
	}
}
