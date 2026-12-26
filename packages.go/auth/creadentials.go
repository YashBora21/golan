package auth

import "fmt"

// Use capital use in outside world
func Login(username string, password string) {
	fmt.Println("logging user", username, password)
}
