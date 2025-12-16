package main

import (
	"fmt"
	"sync"

	"github.com/arifirdaus3/chat"
)

type chatws interface {
	SendMessage(channel, message string) error
	Close() error
}

func main() {
	var _ chatws = (*chat.Client)(nil)
	var sdk chatws
	var sdk2 chatws
	var err error
	sdk, err = chat.NewChat(chat.Config{
		APIKey:   "test",
		Endpoint: "ws://localhost:8080/ws",
	})

	if err != nil {
		panic(err)
	}
	defer sdk.Close()
	sdk2, err = chat.NewChat(chat.Config{
		APIKey:   "test",
		Endpoint: "ws://localhost:8080/ws",
	})
	if err != nil {
		panic(err)
	}
	defer sdk2.Close()
	wg := sync.WaitGroup{}
	wg.Add(1)
	go func() {
		for i := 0; i < 1000; i++ {
			err := sdk.SendMessage("channel1", fmt.Sprintf("%d", i))
			if err != nil {
				panic(err)
			}
		}
		wg.Done()
	}()
	wg.Add(1)
	go func() {
		for i := 0; i < 1000; i++ {
			err := sdk2.SendMessage("channel2", fmt.Sprintf("%d", i))
			if err != nil {
				panic(err)
			}
		}
		wg.Done()
	}()
	wg.Wait()
}
