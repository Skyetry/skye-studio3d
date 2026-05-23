package main

import (
	"net/http"
	"sync"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"go.uber.org/zap"
)

type Notification struct {
	Type      string `json:"type"`
	Message   string `json:"message"`
	OrderID   int    `json:"orderId"`
	OrderType string `json:"orderType"`
	Status    string `json:"status"`
}

type WSClient struct {
	Conn *websocket.Conn
	Mu   sync.Mutex
}

type NotificationHub struct {
	clients map[*WSClient]bool
	mu      sync.Mutex
}

func NewNotificationHub() *NotificationHub {
	return &NotificationHub{
		clients: make(map[*WSClient]bool),
	}
}

var notificationHub = NewNotificationHub()

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func HandleWebSocket(c *gin.Context) {
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		Logger.Warn("failed to upgrade websocket connection", zap.Error(err))
		return
	}

	client := &WSClient{
		Conn: conn,
	}

	notificationHub.AddClient(client)

	Logger.Info("websocket client connected")

	defer func() {
		notificationHub.RemoveClient(client)
		conn.Close()
		Logger.Info("websocket client disconnected")
	}()

	for {
		if _, _, err := conn.NextReader(); err != nil {
			break
		}
	}
}

func (h *NotificationHub) AddClient(client *WSClient) {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.clients[client] = true
}

func (h *NotificationHub) RemoveClient(client *WSClient) {
	h.mu.Lock()
	defer h.mu.Unlock()

	delete(h.clients, client)
}

func (h *NotificationHub) Broadcast(notification Notification) {
	h.mu.Lock()
	clients := make([]*WSClient, 0, len(h.clients))

	for client := range h.clients {
		clients = append(clients, client)
	}

	h.mu.Unlock()

	for _, client := range clients {
		client.Mu.Lock()
		err := client.Conn.WriteJSON(notification)
		client.Mu.Unlock()

		if err != nil {
			Logger.Warn("failed to send websocket notification", zap.Error(err))
			h.RemoveClient(client)
			client.Conn.Close()
		}
	}
}

func NotifyOrderStatusUpdated(orderID int, status string) {
	notificationHub.Broadcast(Notification{
		Type:      "order_status_updated",
		Message:   "Статус заказа обновлён",
		OrderID:   orderID,
		OrderType: "order",
		Status:    status,
	})
}

func NotifyCustomOrderStatusUpdated(orderID int, status string) {
	notificationHub.Broadcast(Notification{
		Type:      "custom_order_status_updated",
		Message:   "Статус индивидуального заказа обновлён",
		OrderID:   orderID,
		OrderType: "custom_order",
		Status:    status,
	})
}
