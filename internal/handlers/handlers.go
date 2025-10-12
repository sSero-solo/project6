package handlers

import (
	"bufio"
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

// запрос get /ulpoad c HTML файла
func IndexHTML(w http.ResponseWriter, r *http.Request) {
	curDir, _ := os.Getwd()
	filePath := filepath.Join(curDir, "index.html")
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		filePath = filepath.Join(curDir, "..", "index.html")
	}

	data, err := os.ReadFile(filePath)
	if err != nil {
		http.Error(w, fmt.Sprintf("error open file: %v", err), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html")
	w.WriteHeader(http.StatusOK)
	w.Write(data)

}

func UploadFile(w http.ResponseWriter, r *http.Request) {
	// Проверяем метод запроса
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Парсим multipart/form-data
	err := r.ParseMultipartForm(32 << 20) // 32 MB limit
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to parse form: %v", err), http.StatusBadRequest)
		return
	}

	// Получаем файл из формы
	file, _, err := r.FormFile("myFile")
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to get file: %v", err), http.StatusBadRequest)
		return
	}
	defer file.Close()

	// Читаем содержимое файла
	scanner := bufio.NewScanner(file)
	var translatedText string
	for scanner.Scan() {
		line := scanner.Text()
		fragment := service.TranslateMorse(line)
		translatedText = translatedText + fragment
	}

	// Сохраняем результат
	curDir, _ := os.Getwd()
	filePath := filepath.Join(curDir, "output.txt") // Лучше использовать отдельный файл для результата
	out, err := os.Create(filePath)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to create file: %v", err), http.StatusInternalServerError)
		return
	}
	defer out.Close()

	_, err = out.WriteString(translatedText)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to write to file: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprint(w, translatedText)
}
