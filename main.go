package main

import (
    "fmt"
    "log"
    "net/http"
    "github.com/gorilla/websocket"
    "github.com/gorilla/mux"
    "github.com/Poushali14devv/chat_app/db"
    "github.com/Poushali14devv/chat_app/handlers"
    "github.com/joho/godotenv"
)

var upgrader = websocket.Upgrader{      //comes from the Gorilla WebSocket library,converts a normal HTTP request into a WebSocket connection.
    CheckOrigin: func(r *http.Request) bool {
        return true // Allow connections from all origins for simplicity
    },
}

func main() {

    err := godotenv.Load()//Calls Load() from the external library github.com/joho/godotenv.‣ It reads your .env file and puts those variables into the environment. Why? So secrets like DB passwords aren’t hardcoded in code.
    if err != nil {
        log.Fatalf("Error loading .env file")
    }

    db.InitPostgres()
    db.InitRedis()

    // Create a new router obj from Gorilla Mux.maps URL paths->handler function ,cleaner then Go's default http.HandleFunc
    r := mux.NewRouter()

    // Set up routes
    r.HandleFunc("/register", handlers.RegisterHandler).Methods("POST")
    r.HandleFunc("/login", handlers.LoginHandler).Methods("GET")
    r.HandleFunc("/logout", handlers.LogoutHandler).Methods("GET")

    // Profile handling with GET and PUT methods
    r.HandleFunc("/profile", func(w http.ResponseWriter, r *http.Request) {
        switch r.Method {
        case "GET":
            handlers.GetProfileHandler(w, r)  // GET: Retrieve user profile
        case "PUT":
            handlers.UpdateProfileHandler(w, r) // PUT: Update user profile
        default:
            http.Error(w, "Invalid HTTP method", http.StatusMethodNotAllowed)
        }
    })

    // Messaging routes with method-specific handlers
    r.HandleFunc("/messages", handlers.SendMessageHandler).Methods("POST")
    r.HandleFunc("/messages", handlers.GetMessagesHandler).Methods("GET")

    r.HandleFunc("/conversations", handlers.ListConversationsHandler).Methods("GET")
    r.HandleFunc("/conversations", handlers.CreateConversationHandler).Methods("POST")
    r.HandleFunc("/conversations/{conversation_id}", handlers.GetConversationHandler).Methods("GET")
    // WebSocket route
    r.HandleFunc("/chat", handlers.HandleWebSocket)

    // Start the server
    fmt.Println("Server starting on :8080...")
    log.Fatal(http.ListenAndServe(":8080", r))
}

// WebSocket handler
//this func is called when someone hits the chat route
func HandleWebSocket(w http.ResponseWriter, r *http.Request) {
    conn, err := upgrader.Upgrade(w, r, nil)
    if err != nil {
        log.Println(err)
        return
    }
    defer conn.Close()//ensures that when this func ends,connection closed.run this at the end ,no matter what

    fmt.Println("New WebSocket connection established")//Prints a message to the server log: a client is now connected.

    // Handle WebSocket communication here (e.g., read messages, send messages)
    for {
        fmt.Println("Waiting for message...")
        msgType, msg, err := conn.ReadMessage()
        if err != nil {
            fmt.Println("Error reading message:", err)
            log.Println(err)
            return
        }
        fmt.Printf("Received message: %s\n", msg)
        // Echo the received message back to the client
        err = conn.WriteMessage(msgType, msg)
        if err != nil {
            fmt.Println("Error writing message:", err)
            log.Println(err)
            return
        }
    }
}
