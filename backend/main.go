package main

import (
	"backend/controllers"
	"backend/db"
	"log"
	"net/http"
	"os"
)

func main() {
	db.Connect()
	checkUserId := 1
	userExists , err := db.UserExistsByID(checkUserId)
	if err != nil {
		return
	}
	if !userExists {
		db.Seed()
	}


	 //Only seed if SEED=true
	if os.Getenv("SEED") == "true" {
		if err := db.Seed(); err != nil {
			log.Fatal("Seeding failed:", err)
		}
		return // exit after seeding
	}

	mux := http.NewServeMux()

	// Public endpoints
	mux.HandleFunc("/register", controllers.Register)
	mux.HandleFunc("/login", controllers.Login)
	mux.HandleFunc("/logout", controllers.Logout)

	// Protected endpoints
	mux.HandleFunc("GET /me", controllers.AuthMiddleware(controllers.GetMe))
	mux.HandleFunc("GET /me/profile", controllers.AuthMiddleware(controllers.GetMeProfile))
	mux.HandleFunc("GET /me/bio", controllers.AuthMiddleware(controllers.GetMeBio))
	mux.HandleFunc("PUT /me/profile/edit", controllers.AuthMiddleware(controllers.UpdateProfile)) ///me/profile/edit

	mux.HandleFunc("GET /users/{id}", controllers.AuthMiddleware(controllers.GetUser))
	mux.HandleFunc("GET /users/{id}/profile", controllers.AuthMiddleware(controllers.GetUserProfile))
	mux.HandleFunc("GET /users/{id}/bio", controllers.AuthMiddleware(controllers.GetUserBio))


	mux.HandleFunc("/recommendations", controllers.AuthMiddleware(controllers.GetRecommendationsFilter)) //GetRecommendationsFilter
	mux.HandleFunc("/locations", controllers.AuthMiddleware(controllers.GetLocations)) 

	mux.HandleFunc("/connections", controllers.AuthMiddleware(controllers.ConnectionsHandler))
	mux.HandleFunc("/connections/", controllers.AuthMiddleware(controllers.UpdateConnectionHandler))

	mux.HandleFunc("/chat", controllers.AuthMiddleware(controllers.WSHandler))
	mux.HandleFunc("/chat/connections", controllers.AuthMiddleware(controllers.ChatConnectionsHandler))


	// typing indicator
	mux.HandleFunc("/chat/typing", controllers.AuthMiddleware(controllers.TypingHandler))

	mux.HandleFunc("/chats", controllers.AuthMiddleware(controllers.ChatsListHandler))
	// irouter setup
	mux.HandleFunc("/chat/read", controllers.AuthMiddleware(controllers.MarkReadHandler))

	mux.HandleFunc("/me/upload-profile-picture", controllers.AuthMiddleware(controllers.UploadProfilePictureHandler))

	// Photo gallery endpoints — add these alongside your existing /me routes
	mux.HandleFunc("GET /me/photos", controllers.AuthMiddleware(controllers.GetPhotosHandler))
	mux.HandleFunc("POST /me/photos", controllers.AuthMiddleware(controllers.UploadPhotoHandler))
	mux.HandleFunc("DELETE /me/photos/{id}", controllers.AuthMiddleware(controllers.DeletePhotoHandler))
	mux.HandleFunc("PATCH /me/photos/{id}/primary", controllers.AuthMiddleware(controllers.SetPrimaryPhotoHandler))
	mux.HandleFunc("PUT /me/photos/reorder", controllers.AuthMiddleware(controllers.ReorderPhotosHandler))
	mux.Handle("/uploads/", http.StripPrefix("/uploads/", http.FileServer(http.Dir("./uploads"))))
	mux.HandleFunc("GET /users/{id}/photos", controllers.AuthMiddleware(controllers.GetUserPhotosHandler))
		
	// Delete Profile Picture Route
	mux.HandleFunc("/me/profile-picture", controllers.AuthMiddleware(controllers.DeleteProfilePictureHandler))
	// Static files
	mux.Handle("/static/", http.StripPrefix(
		"/static/",
		http.FileServer(http.Dir("./static")), 
	))

	// Websocket handler Ruote

	mux.HandleFunc("/ws", controllers.WSHandler)

	mux.HandleFunc("DELETE /connections/{id}", controllers.AuthMiddleware(controllers.DisconnectUser))//controllers.DisconnectUser).Methods("DELETE")
	mux.HandleFunc("DELETE /recommendations/{id}", controllers.AuthMiddleware(controllers.DismissRecommendation))

	mux.HandleFunc("/valid", controllers.AuthMiddleware(controllers.Valid))

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Println("Server running on port", port)
	handler := enableCORS(mux)
	log.Fatal(http.ListenAndServe(":"+port, handler))
}

func enableCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		w.Header().Set("Access-Control-Allow-Origin", "http://localhost:3000")
		w.Header().Set("Access-Control-Allow-Credentials", "true")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}