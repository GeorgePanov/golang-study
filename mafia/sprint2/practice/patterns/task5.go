package patterns

import (
	"fmt"
	"math/rand/v2"
	"sync"
	"time"
)

type resultStr struct {
	fileName string
	fileSize int
}

func workerTask5(jobs []string, workers int) <-chan *resultStr {
	var wg sync.WaitGroup
	jobsChan := make(chan string)
	output := make(chan *resultStr, 2)

	for i := 1; i <= workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for job := range jobsChan {
				fmt.Printf("--> Worker %d take job\n", i)

				time.Sleep(time.Duration(rand.IntN(5)+1) * time.Second)
				fileSize := rand.IntN(901) + 100

				output <- &resultStr{
					fileName: job,
					fileSize: fileSize,
				}
			}
		}()
	}

	go func() {
		wg.Wait()
		close(output)
	}()

	go func() {
		for _, job := range jobs {
			jobsChan <- job
		}
		close(jobsChan)
	}()

	return output
}

func task5() {
	images := []string{
		"photo1.jpg",
		"photo2.jpg",
		"photo3.jpg",
		"photo4.jpg",
		"photo5.jpg",
		"photo6.jpg",
		"photo7.jpg",
		"photo8.jpg",
	}

	results := workerTask5(images, 3)

	for result := range results {
		fmt.Println(*result)
	}
}
