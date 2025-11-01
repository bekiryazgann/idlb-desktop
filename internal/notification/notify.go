package notification

import (
	"fmt"

	"github.com/go-toast/toast"
)

func Notify(title, message string) {
	notification := toast.Notification{
		AppID:   "İstanbul Diagnostic",
		Title:   title,
		Message: message,
		Audio:   toast.Default,
		Icon:    "C:/Users/DELL/Desktop/idlb-go/assets/logo.png",
	}
	if err := notification.Push(); err != nil {
		fmt.Println("Bildirim gönderilemedi:", err)
	}
}
