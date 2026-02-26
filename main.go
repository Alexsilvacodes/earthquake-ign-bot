package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	eq "github.com/Alexsilvacodes/earthquake-ign-bot/earthquake_ign"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/joho/godotenv"
)

const pageSize = 10

type ChatState struct {
	Earthquakes  []eq.Earthquake
	RegionFilter *eq.Region
	MagFilter    *float64
	Page         int
}

var chatStates = make(map[int64]*ChatState)

func getState(chatID int64) *ChatState {
	if s, ok := chatStates[chatID]; ok {
		return s
	}
	s := &ChatState{}
	chatStates[chatID] = s
	return s
}

func sendMessage(msg tgbotapi.MessageConfig, bot *tgbotapi.BotAPI) {
	if _, err := bot.Send(msg); err != nil {
		log.Println("Error sending message:", err)
	}
}

func deleteMessage(chatID int64, messageID int, bot *tgbotapi.BotAPI) {
	bot.Request(tgbotapi.DeleteMessageConfig{
		ChatID:    chatID,
		MessageID: messageID,
	})
}

func fetchAndStore(state *ChatState) error {
	earthquakes, err := eq.FetchEarthquakes()
	if err != nil {
		return err
	}
	state.Earthquakes = earthquakes
	state.RegionFilter = nil
	state.MagFilter = nil
	state.Page = 0
	return nil
}

func applyFilters(state *ChatState) []eq.Earthquake {
	var filtered []eq.Earthquake
	for _, e := range state.Earthquakes {
		if state.RegionFilter != nil && eq.ClassifyRegion(e) != *state.RegionFilter {
			continue
		}
		if state.MagFilter != nil && e.Magnitude < *state.MagFilter {
			continue
		}
		filtered = append(filtered, e)
	}
	return filtered
}

func totalPages(total int) int {
	if total == 0 {
		return 1
	}
	return (total + pageSize - 1) / pageSize
}

func buildEarthquakeList(filtered []eq.Earthquake, page int) string {
	if len(filtered) == 0 {
		return "No se encontraron terremotos con los filtros seleccionados."
	}

	pages := totalPages(len(filtered))
	if page >= pages {
		page = pages - 1
	}

	start := page * pageSize
	end := start + pageSize
	if end > len(filtered) {
		end = len(filtered)
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("🌍 *Últimos terremotos en España* (pág. %d/%d)\n\n", page+1, pages))

	for i := start; i < end; i++ {
		e := filtered[i]
		emoji := eq.SeverityEmoji(e.Magnitude)
		dateStr := e.DateTime.Format("02/01/2006 15:04")
		sb.WriteString(fmt.Sprintf(
			"%s *%s* — %s\n📍 %s\n🕒 %s\n\n",
			emoji, eq.FormatMagnitude(e.Magnitude), eq.RegionDisplayName(eq.ClassifyRegion(e)),
			e.Location, dateStr,
		))
	}

	sb.WriteString(fmt.Sprintf("_Mostrando %d-%d de %d resultados_\n", start+1, end, len(filtered)))

	return sb.String()
}

func buildFilterKeyboard(state *ChatState, totalFiltered int) tgbotapi.InlineKeyboardMarkup {
	var rows [][]tgbotapi.InlineKeyboardButton

	// Region filter row
	var regionBtns []tgbotapi.InlineKeyboardButton
	for _, r := range eq.AllRegions() {
		label := eq.RegionDisplayName(r)
		if state.RegionFilter != nil && *state.RegionFilter == r {
			label = "✅ " + label
		}
		regionBtns = append(regionBtns, tgbotapi.NewInlineKeyboardButtonData(label, "region:"+eq.RegionCallbackName(r)))
	}
	// Split regions into two rows
	rows = append(rows, regionBtns[:3])
	rows = append(rows, regionBtns[3:])

	// Magnitude filter row
	magValues := []float64{1, 2, 3, 4, 5}
	var magBtns []tgbotapi.InlineKeyboardButton
	for _, m := range magValues {
		label := fmt.Sprintf("≥ %.0f", m)
		if state.MagFilter != nil && *state.MagFilter == m {
			label = "✅ " + label
		}
		magBtns = append(magBtns, tgbotapi.NewInlineKeyboardButtonData(label, "mag:"+strconv.FormatFloat(m, 'f', 0, 64)))
	}
	rows = append(rows, magBtns)

	// Pagination row
	pages := totalPages(totalFiltered)
	if pages > 1 {
		var pagBtns []tgbotapi.InlineKeyboardButton
		if state.Page > 0 {
			pagBtns = append(pagBtns, tgbotapi.NewInlineKeyboardButtonData("⬅️ Anterior", "page:"+strconv.Itoa(state.Page-1)))
		}
		pagBtns = append(pagBtns, tgbotapi.NewInlineKeyboardButtonData(fmt.Sprintf("%d/%d", state.Page+1, pages), "noop"))
		if state.Page < pages-1 {
			pagBtns = append(pagBtns, tgbotapi.NewInlineKeyboardButtonData("Siguiente ➡️", "page:"+strconv.Itoa(state.Page+1)))
		}
		rows = append(rows, pagBtns)
	}

	// Refresh button
	rows = append(rows, []tgbotapi.InlineKeyboardButton{
		tgbotapi.NewInlineKeyboardButtonData("🔄 Actualizar", "refresh"),
	})

	return tgbotapi.NewInlineKeyboardMarkup(rows...)
}

func eventLink(eventID string) string {
	return "https://www.ign.es/web/ign/portal/ultimos-terremotos/-/ultimos-terremotos/get10dias?evid=" + eventID
}

func buildLatestEarthquakesMessage(earthquakes []eq.Earthquake) string {
	count := 5
	if len(earthquakes) < count {
		count = len(earthquakes)
	}

	var sb strings.Builder
	sb.WriteString("🌍 *Últimos 5 terremotos registrados*\n\n")

	for i := 0; i < count; i++ {
		e := earthquakes[i]
		emoji := eq.SeverityEmoji(e.Magnitude)
		dateStr := e.DateTime.Format("02/01/2006 15:04:05")
		region := eq.RegionDisplayName(eq.ClassifyRegion(e))

		sb.WriteString(fmt.Sprintf(
			"%s *Magnitud:* %s\n"+
				"📍 *Ubicación:* %s\n"+
				"🗺 *Región:* %s\n"+
				"🕒 *Fecha (UTC):* %s\n"+
				"📐 *Coordenadas:* %.4f, %.4f\n"+
				"📏 *Profundidad:* %.1f km\n"+
				"🔗 [Más info](%s)\n\n",
			emoji, eq.FormatMagnitude(e.Magnitude),
			e.Location, region, dateStr,
			e.Lat, e.Long, e.Depth, eventLink(e.EventID),
		))
	}

	return sb.String()
}

func main() {
	godotenv.Load(".env")
	token := os.Getenv("TELEGRAM_TOKEN")

	bot, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		panic(err)
	}

	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates := bot.GetUpdatesChan(u)

	for update := range updates {
		if update.Message == nil && update.CallbackQuery == nil {
			continue
		}

		if update.Message != nil {
			chatID := update.Message.Chat.ID

			switch update.Message.Text {
			case "/start", "/start@EarthquakeIGNBot":
				deleteMessage(chatID, update.Message.MessageID, bot)

				msg := tgbotapi.NewMessage(chatID, "")
				msg.Text = "🌍 *Bot de Terremotos en España*\n\n" +
					"Datos del Instituto Geográfico Nacional (IGN)\n\n" +
					"*Comandos disponibles:*\n" +
					"/terremotos — Últimos terremotos con filtros\n" +
					"/ultimos — Últimos 5 terremotos con detalle"
				msg.ParseMode = tgbotapi.ModeMarkdown

				sendMessage(msg, bot)

			case "/terremotos", "/terremotos@EarthquakeIGNBot":
				deleteMessage(chatID, update.Message.MessageID, bot)

				state := getState(chatID)
				if err := fetchAndStore(state); err != nil {
					msg := tgbotapi.NewMessage(chatID, "❌ Error obteniendo datos del IGN. Inténtalo de nuevo.")
					sendMessage(msg, bot)
					continue
				}

				filtered := applyFilters(state)
				text := buildEarthquakeList(filtered, state.Page)
				keyboard := buildFilterKeyboard(state, len(filtered))

				msg := tgbotapi.NewMessage(chatID, text)
				msg.ParseMode = tgbotapi.ModeMarkdown
				msg.ReplyMarkup = keyboard

				sendMessage(msg, bot)

			case "/ultimos", "/ultimos@EarthquakeIGNBot":
				deleteMessage(chatID, update.Message.MessageID, bot)

				state := getState(chatID)
				if err := fetchAndStore(state); err != nil {
					msg := tgbotapi.NewMessage(chatID, "❌ Error obteniendo datos del IGN. Inténtalo de nuevo.")
					sendMessage(msg, bot)
					continue
				}

				if len(state.Earthquakes) == 0 {
					msg := tgbotapi.NewMessage(chatID, "No hay terremotos registrados.")
					sendMessage(msg, bot)
					continue
				}

				text := buildLatestEarthquakesMessage(state.Earthquakes)
				msg := tgbotapi.NewMessage(chatID, text)
				msg.ParseMode = tgbotapi.ModeMarkdown
				msg.DisableWebPagePreview = true
				msg.ReplyMarkup = tgbotapi.NewInlineKeyboardMarkup(
					tgbotapi.NewInlineKeyboardRow(
						tgbotapi.NewInlineKeyboardButtonData("🔄 Actualizar", "refresh_ultimos"),
					),
				)

				sendMessage(msg, bot)
			}

		} else if update.CallbackQuery != nil {
			chatID := update.CallbackQuery.Message.Chat.ID
			state := getState(chatID)

			deleteMessage(chatID, update.CallbackQuery.Message.MessageID, bot)

			data := update.CallbackQuery.Data

			switch {
			case data == "refresh":
				if err := fetchAndStore(state); err != nil {
					msg := tgbotapi.NewMessage(chatID, "❌ Error actualizando datos.")
					sendMessage(msg, bot)
					continue
				}

				filtered := applyFilters(state)
				text := buildEarthquakeList(filtered, state.Page)
				keyboard := buildFilterKeyboard(state, len(filtered))

				msg := tgbotapi.NewMessage(chatID, text)
				msg.ParseMode = tgbotapi.ModeMarkdown
				msg.ReplyMarkup = keyboard

				sendMessage(msg, bot)

			case data == "refresh_ultimos":
				if err := fetchAndStore(state); err != nil {
					msg := tgbotapi.NewMessage(chatID, "❌ Error actualizando datos.")
					sendMessage(msg, bot)
					continue
				}

				if len(state.Earthquakes) == 0 {
					msg := tgbotapi.NewMessage(chatID, "No hay terremotos registrados.")
					sendMessage(msg, bot)
					continue
				}

				text := buildLatestEarthquakesMessage(state.Earthquakes)
				msg := tgbotapi.NewMessage(chatID, text)
				msg.ParseMode = tgbotapi.ModeMarkdown
				msg.DisableWebPagePreview = true
				msg.ReplyMarkup = tgbotapi.NewInlineKeyboardMarkup(
					tgbotapi.NewInlineKeyboardRow(
						tgbotapi.NewInlineKeyboardButtonData("🔄 Actualizar", "refresh_ultimos"),
					),
				)

				sendMessage(msg, bot)

			case data == "noop":
				// Re-send same state (page indicator clicked)
				filtered := applyFilters(state)
				text := buildEarthquakeList(filtered, state.Page)
				keyboard := buildFilterKeyboard(state, len(filtered))

				msg := tgbotapi.NewMessage(chatID, text)
				msg.ParseMode = tgbotapi.ModeMarkdown
				msg.ReplyMarkup = keyboard

				sendMessage(msg, bot)

			case strings.HasPrefix(data, "page:"):
				pageStr := strings.TrimPrefix(data, "page:")
				pageVal, err := strconv.Atoi(pageStr)
				if err != nil {
					continue
				}
				state.Page = pageVal

				filtered := applyFilters(state)
				text := buildEarthquakeList(filtered, state.Page)
				keyboard := buildFilterKeyboard(state, len(filtered))

				msg := tgbotapi.NewMessage(chatID, text)
				msg.ParseMode = tgbotapi.ModeMarkdown
				msg.ReplyMarkup = keyboard

				sendMessage(msg, bot)

			case strings.HasPrefix(data, "region:"):
				regionName := strings.TrimPrefix(data, "region:")
				region := eq.RegionFromCallback(regionName)

				if state.RegionFilter != nil && *state.RegionFilter == region {
					state.RegionFilter = nil
				} else {
					state.RegionFilter = &region
				}
				state.Page = 0

				filtered := applyFilters(state)
				text := buildEarthquakeList(filtered, state.Page)
				keyboard := buildFilterKeyboard(state, len(filtered))

				msg := tgbotapi.NewMessage(chatID, text)
				msg.ParseMode = tgbotapi.ModeMarkdown
				msg.ReplyMarkup = keyboard

				sendMessage(msg, bot)

			case strings.HasPrefix(data, "mag:"):
				magStr := strings.TrimPrefix(data, "mag:")
				magVal, err := strconv.ParseFloat(magStr, 64)
				if err != nil {
					continue
				}

				if state.MagFilter != nil && *state.MagFilter == magVal {
					state.MagFilter = nil
				} else {
					state.MagFilter = &magVal
				}
				state.Page = 0

				filtered := applyFilters(state)
				text := buildEarthquakeList(filtered, state.Page)
				keyboard := buildFilterKeyboard(state, len(filtered))

				msg := tgbotapi.NewMessage(chatID, text)
				msg.ParseMode = tgbotapi.ModeMarkdown
				msg.ReplyMarkup = keyboard

				sendMessage(msg, bot)
			}
		}
	}
}
