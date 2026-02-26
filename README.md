# earthquake-ign-bot

Telegram bot that shows recent earthquakes in Spain using data from the [Instituto Geográfico Nacional (IGN)](https://www.ign.es/).

## Features

- Real-time earthquake data from the last 10 days (magnitude >= 1.5)
- Filter by region: Canarias, Andalucía, Mediterráneo, Atlántico, Otras
- Filter by minimum magnitude: >= 1, 2, 3, 4, 5
- Paginated results (10 per page)
- Severity indicators: 🟢 < 3, 🟡 >= 3, 🟠 >= 4, 🔴 >= 5
- Detail view with coordinates, depth, and link to IGN

## Commands

| Command | Description |
|---------|-------------|
| `/start` | Welcome message with available commands |
| `/terremotos` | List earthquakes with filters and pagination |
| `/ultimos` | Last 5 earthquakes with full detail |

## Setup

1. Create a bot with [@BotFather](https://t.me/BotFather) and get your token
2. Clone the repo and configure the token:

```bash
git clone https://github.com/Alexsilvacodes/earthquake-ign-bot.git
cd earthquake-ign-bot
echo "TELEGRAM_TOKEN=your_token_here" > .env
```

3. Run:

```bash
go run main.go
```

## Docker

```bash
docker build -t earthquake-ign-bot .
docker run -e TELEGRAM_TOKEN=your_token_here earthquake-ign-bot
```

## Data source

Earthquake data is scraped from the IGN's [últimos terremotos](https://www.ign.es/web/ign/portal/ultimos-terremotos/-/ultimos-terremotos/get10dias) page, which lists all earthquakes from the last 10 days in the Iberian Peninsula and Canary Islands with magnitude >= 1.5.

## License

GNU General Public License v3.0
