package chat

import (
	"fmt"
	"io"
	"net/http"

	"github.com/gorilla/websocket"
)

type Config struct {
	APIKey   string
	Endpoint string
}

type Client struct {
	config Config
	conn   *websocket.Conn
}

func NewChat(config Config) (*Client, error) {
	dialer := websocket.Dialer{}
	headers := http.Header{}
	headers.Add("Authorization", config.APIKey)

	conn, resp, err := dialer.Dial(config.Endpoint, headers)
	if err != nil {
		if resp != nil {
			return nil, handleDialError(resp)
		}
		return nil, err
	}
	return &Client{
		config: config,
		conn:   conn,
	}, nil
}
func handleDialError(resp *http.Response) error {
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	return fmt.Errorf("status: %d, %s", resp.StatusCode, body)
}

func (c *Client) SendMessage(channel, message string) error {
	if err := c.conn.WriteJSON(map[string]string{
		"channel": channel,
		"message": message,
	}); err != nil {
		return err
	}

	_, _, err := c.conn.ReadMessage()
	if err != nil {
		return err
	}

	return nil
}

func (c *Client) Close() error {
	if c.conn != nil {
		c.conn.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""))
		return c.conn.Close()
	}
	return nil
}
