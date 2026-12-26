# Process Notify Agent

Get a Telegram message when a Docker container starts, exits, restarts or changes health status. The agent runs on your host and sends events directly to your bot. You don't need an Upwatchly account.

A container that exits with code 0 shows up as `completed`. For example, a nightly backup might send this message:

```text
✅ nightly-backup
Host: db-01
Image: postgres:17
Status: completed
Time: 2026-12-20 02:14:03

#host_db_01 #img_postgres #ctr_nightly_backup
```

Search for a tag in Telegram to see a container's history across runs.

## Run on the Docker host

You'll need Go 1.24 or later, access to a running Docker daemon and a Telegram bot. Create a bot with [BotFather](https://t.me/BotFather), start a chat with it or add it to a group, then send a message. You can find the chat ID in `message.chat.id` in [getUpdates](https://core.telegram.org/bots/api#getupdates) if the bot uses polling and has no webhook.

```sh
git clone https://github.com/upWatchly/process-notify-agent.git
cd process-notify-agent
go build -o notify-agent ./cmd/agent
```

Set `BOT_TOKEN` and `CHAT_ID` in the agent's environment through your secret manager or shell. Keep the token out of shell history and version control. Then run:

```sh
./notify-agent
```

In another terminal, run `docker run --rm alpine:3 true`. Look for a start message followed by a completion message. Only events that occur while the agent is connected are forwarded.

## Run in Docker on Linux

From the repository directory, with the same environment variables set:

```sh
docker build -t process-notify-agent .
docker run -d --name process-notify-agent --restart unless-stopped \
  --hostname "$(hostname)" \
  --group-add "$(stat -c '%g' /var/run/docker.sock)" \
  -v /var/run/docker.sock:/var/run/docker.sock:ro \
  -e BOT_TOKEN -e CHAT_ID process-notify-agent
```

The image runs as a non-root user. The additional group grants access to the socket. **Docker socket access can give a process control of the host**, even with a read-only mount. Use a trusted Docker host. For a restricted setup, expose only the API endpoints needed for event streaming and version negotiation through a socket proxy.

## Configuration

| Setting | Purpose |
| --- | --- |
| `BOT_TOKEN` | Required Telegram bot token. |
| `CHAT_ID` | Required destination chat or channel ID. The bot must be able to post there. |
| `DOCKER_HOST` | Optional Docker endpoint. Defaults to the local Docker socket on Linux. |
| `--filter` | Comma-separated Docker events. Defaults to `start,die,restart,health_status`. |
| `--sources` | Defaults to `docker`, the only source available today. |

To receive just exits and restarts, run `./notify-agent --filter=die,restart`. Successful exits are included. The agent logs delivery failures and does not retry missed messages. If the Docker event stream disconnects, the agent exits so a service manager can restart it.

## Roadmap

We plan to add three event sources:

- **systemd** on Linux for changes in unit state and failed services via D-Bus.
- **Supervisor** for process exits and failed starts via its event listener protocol.
- **PM2** for Node.js process restarts and exits via the PM2 event bus.

These integrations are still in the planning stage. There are no release dates yet.

## Development

Run `go test ./...` and `go vet ./...`. To include the Docker integration test, pull `alpine:3` first and run `NOTIFY_TEST_ALPINE=alpine:3 go test -count=1 ./...` on a test host. The test starts a temporary container and removes it on exit.

Built by [Upwatchly](https://upwatchly.com/) · [MIT license](LICENSE)
