package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"

	_ "github.com/joho/godotenv/autoload"
)

func main() {
	apiKey := os.Getenv("YOUTUBE_API_KEY")
	if apiKey == "" {
		sendNotification("no api key was provided")
	}

	clip, err := getClipboard()
	if err != nil {
		sendNotification(err.Error())
		return
	}

	id, err := getPlaylistID(clip)
	if err != nil {
		sendNotification(err.Error())
		return
	}

	dur, err := getPlaylistLength(id, apiKey)
	if err != nil {
		sendNotification(err.Error())
		return
	}

	err = sendNotification(
		fmt.Sprintf(
			"%d Hours, %d Minutes, %d Seconds",
			int(dur.Hours()),
			int(dur.Minutes())%60,
			int(dur.Seconds())%60,
		),
	)
}

func getClipboard() (string, error) {
	out, err := exec.Command("xclip", "-o").Output()
	if err != nil {
		return "", errors.New("failed to retrieve clipboard")
	}
	return string(out), nil
}

func sendNotification(body string) error {
	err := exec.Command("notify-send", "Playlist Length", body).Run()
	if err != nil {
		return errors.New("failed to send notification")
	}
	return nil
}
