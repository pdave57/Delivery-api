package utils

import (
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {return true},
}

type Client struct {
	Conn *websocket.Conn
	OrderID uint
}

var clients = make(map[*Client]bool)
var mu sync.Mutex