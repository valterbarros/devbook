package main

import (
	"example/devbook/internal/config"
	"example/devbook/internal/cookies"
	"example/devbook/internal/router"
	"example/devbook/internal/utils"
	"fmt"
	"log"
	"net/http"
)

// TODO: move that
// func init() {
// 	key := make([]byte, 64)

// 	if _, err := rand.Read(key); err != nil {
// 		log.Fatal(err)
// 	}

// 	strBase64 := base64.StdEncoding.EncodeToString(key)
// 	fmt.Println("strBase64", strBase64)
// }

// func init() {
// 	hashKey := hex.EncodeToString(securecookie.GenerateRandomKey(16))
// 	fmt.Println(hashKey)

// 	blockKey := hex.EncodeToString(securecookie.GenerateRandomKey(16))
// 	fmt.Println(blockKey)
// }

func main() {
	config.Load()
	cookies.Config()
	utils.LoadTemplates()

	r := router.Generate()

	fmt.Printf("Listening at http://localhost:%d", config.Port)
	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%d", config.Port), r))
}
