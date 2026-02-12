package downloader

import (
	"fmt"
	"io"
	"net/http"
	"os"
)

func Download(link string) ([]byte, string, error) {

	client := &http.Client{}
	os.MkdirAll("asdfas", 0755)
	req, err := http.NewRequest("GET", link, nil)
	if err != nil {

	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("wrong status code:%d", resp.StatusCode)
	}
	data, err := io.ReadAll(resp.Body)

	return data, resp.Header.Get("Content-Type"), err
}
