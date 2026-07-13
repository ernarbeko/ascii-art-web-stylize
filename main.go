package main

import (
	"fmt"
	"html/template"
	"net/http"
	"os"
	"strings"
)

type PageData struct {
	Text   string
	Banner string
	Color  string
	Result string
	Error  string
}

var colorMap = map[string]string{
	"green":        "#39ff14", // Cyber Green
	"red":          "#ff3333", // Neon Red
	"blue":         "#3399ff", // Electric Blue
	"yellow":       "#ffff33", // Bright Yellow
	"purple":       "#bc8cff", // Acid Purple
	"orange":       "#ffa500", // Sunset Orange
	"white":        "#ffffff", // Classic White
	"pink":         "#ff66cc", // Hot Pink
	"cyan":         "#00ffff", // Matrix Cyan
	"lime":         "#ccff00", // Lime Shock
	"gold":         "#ffd700", // Gold Accent
	"magenta":      "#ff00ff", // Magenta Madness
	"mint":         "#99ffcc", // Mint Fresh
	"ice-blue":     "#a0e6ff", // Ice Blue
	"crimson":      "#dc143c", // Crimson Ghost
	"violet":       "#8a2be2", // Deep Violet
	"laser-salmon": "#ff6e4a", // Laser Salmon
}

func main() {
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/ascii-art", asciiHandler)
	fs := http.FileServer(http.Dir("static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	fmt.Println("Сервер запущен на http://localhost:8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Ошибка запуска сервера: %v\n", err)
		os.Exit(1)
	}
}

func renderErrorPage(w http.ResponseWriter, status int, message string) {
	w.WriteHeader(status)
	tmpl, err := template.ParseFiles("templates/error.html")
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, PageData{Error: message})
}

func renderFormError(w http.ResponseWriter, status int, data PageData) {
	w.WriteHeader(status)
	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, data)
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		renderErrorPage(w, http.StatusNotFound, "Страница не найдена.")
		return
	}
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		fmt.Fprintf(w, "405 Method Not Allowed")
		return
	}
	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprintf(w, "500 Internal Server Error: %v", err)
		return
	}
	tmpl.Execute(w, nil)
}

func asciiHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		fmt.Fprintf(w, "405 Method Not Allowed")
		return
	}

	text := r.FormValue("text")
	banner := r.FormValue("banner")
	color := r.FormValue("color")

	if text == "" || banner == "" || color == "" {
		renderFormError(w, http.StatusBadRequest, PageData{
			Text:   text,
			Banner: banner,
			Color:  colorMap[color],
			Error:  "Заполните все поля: текст, баннер и цвет.",
		})
		return
	}
	if banner != "standard" && banner != "shadow" && banner != "thinkertoy" {
		renderFormError(w, http.StatusBadRequest, PageData{
			Text:  text,
			Error: "Выбран недопустимый баннер.",
		})
		return
	}
	hexColor, exists := colorMap[color]
	if !exists {
		renderFormError(w, http.StatusBadRequest, PageData{
			Text:   text,
			Banner: banner,
			Error:  "Выбран недопустимый цвет.",
		})
		return
	}

	bannerLines, err := readBannerFile(banner + ".txt")
	if err != nil {
		renderErrorPage(w, http.StatusInternalServerError, "Не удалось загрузить файл баннера. Попробуйте позже.")
		return
	}

	text = strings.ReplaceAll(text, "\r\n", "\n")

	var finalResult strings.Builder
	parts := strings.Split(text, "\n")

	for i, part := range parts {
		if part == "" {
			if i < len(parts)-1 {
				finalResult.WriteString("\n")
			}
			continue
		}
		asciiWord, err := generateAsciiWord(part, bannerLines)
		if err != nil {
			renderFormError(w, http.StatusBadRequest, PageData{
				Text:   text,
				Banner: banner,
				Color:  hexColor,
				Error:  "Поддерживается только латиница, цифры и базовые символы. Кириллица не входит в баннер.",
			})
			return
		}
		finalResult.WriteString(asciiWord)
	}

	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprintf(w, "500 Internal Server Error")
		return
	}

	data := PageData{
		Text:   text,
		Banner: banner,
		Color:  hexColor,
		Result: finalResult.String(),
	}

	tmpl.Execute(w, data)
}

func readBannerFile(filename string) ([]string, error) {
	content, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	normalized := strings.ReplaceAll(string(content), "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "")
	return strings.Split(normalized, "\n"), nil
}

func generateAsciiWord(word string, bannerLines []string) (string, error) {
	const charHeight = 8
	var output [charHeight]strings.Builder

	for _, runeVal := range word {
		if runeVal < 32 || runeVal > 126 {
			return "", fmt.Errorf("invalid character")
		}
		startIndex := int(runeVal-32)*9 + 1
		for i := 0; i < charHeight; i++ {
			if startIndex+i < len(bannerLines) {
				output[i].WriteString(bannerLines[startIndex+i])
			}
		}
	}

	var res strings.Builder
	for i := 0; i < charHeight; i++ {
		res.WriteString(output[i].String() + "\n")
	}
	return res.String(), nil
}
