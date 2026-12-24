package projectTwo

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"
)

/**
Мини-проект: параллельный проверщик сайтов

Программа проверяет, какие сайты из списка открываются:
1. Список из 10 адресов лежит прямо в коде, в слайсе.
2. Сайты проверяются параллельно, но не больше трёх одновременно (семафор из урока про паттерны).
3. На каждый запрос таймаут 5 секунд через context.
4. Для каждого сайта печатаешь адрес и статус-код или ошибку. В конце — сколько сайтов открылось.
5. go run -race . не находит гонок.
*/

func Run() {
	webSites := []string{
		"https://google.com",
		"https://yandex.ru",
		"https://github.com",
		"https://stackoverflow.com",
		"https://youtube.com",
		"https://wikipedia.org",
		"https://reddit.com",
		"https://amazon.com",
		"https://microsoft.com",
		"https://apple.com",
		"https://openai.com",
		"https://golang.org",
		"https://go.dev",
		"https://habr.com",
		"https://vk.com",
		"https://telegram.org",
		"https://twitch.tv",
		"https://linkedin.com",
		"https://cloudflare.com",
		"https://mozilla.org",
	}

	var mx sync.Mutex
	var wg sync.WaitGroup

	sem := make(chan struct{}, 3)
	successfullyOpenedWebsites := 0

	for _, site := range webSites {
		sem <- struct{}{}
		wg.Add(1)

		go func(site string) {
			defer wg.Done()
			defer func() { <-sem }()

			code, err := check(site)
			if err != nil {
				fmt.Printf("❌ %-35s | Ошибка: %v\n", site, err)
				return
			}

			fmt.Printf("✅ %-35s | HTTP Status: %d\n", site, code)

			mx.Lock()
			successfullyOpenedWebsites++
			mx.Unlock()
		}(site)
	}

	wg.Wait()

	fmt.Println("Успешно открыто:", successfullyOpenedWebsites)
}

func check(url string) (int, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return 0, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	return resp.StatusCode, nil
}
