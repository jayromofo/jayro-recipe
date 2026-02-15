package handlers

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/joho/godotenv"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	googleapi "google.golang.org/api/googleapi"
)


type Tokeninfo struct {
	// Audience: Who is the intended audience for this token. In general the same
	// as issued_to.
	Audience string `json:"audience,omitempty"`
	// Email: The email address of the user. Present only if the email scope is
	// present in the request.
	Email string `json:"email,omitempty"`
	// ExpiresIn: The expiry time of the token, as number of seconds left until
	// expiry.
	ExpiresIn int64 `json:"expires_in,omitempty"`
	// IssuedTo: To whom was the token issued to. In general the same as audience.
	IssuedTo string `json:"issued_to,omitempty"`
	// Scope: The space separated list of scopes granted to this token.
	Scope string `json:"scope,omitempty"`
	// UserId: The obfuscated user id.
	UserId string `json:"user_id,omitempty"`
	// VerifiedEmail: Boolean flag which is true if the email address is verified.
	// Present only if the email scope is present in the request.
	VerifiedEmail bool `json:"verified_email,omitempty"`

	// ServerResponse contains the HTTP response code and headers from the server.
	googleapi.ServerResponse `json:"-"`
	// ForceSendFields is a list of field names (e.g. "Audience") to
	// unconditionally include in API requests. By default, fields with empty or
	// default values are omitted from API requests. See
	// https://pkg.go.dev/google.golang.org/api#hdr-ForceSendFields for more
	// details.
	ForceSendFields []string `json:"-"`
	// NullFields is a list of field names (e.g. "Audience") to include in API
	// requests with the JSON null value. By default, fields with empty values are
	// omitted from API requests. See
	// https://pkg.go.dev/google.golang.org/api#hdr-NullFields for more details.
	NullFields []string `json:"-"`
}

// type TokeninfoCall struct {
// 	s          *Service
// 	urlParams_ gensupport.URLParams
// 	ctx_       context.Context
// 	header_    http.Header
// }


// todo: wire for dev/prod
	var (googleConfig = &oauth2.Config{						
		RedirectURL: "http://localhost:3000/auth/callback",
		Scopes: []string{
			"https://www.googleapis.com/auth/userinfo.email",
			"https://www.googleapis.com/auth/userinfo.profile",
			},
		Endpoint: google.Endpoint,
		}

		stateStore = make(map[string]time.Time)

	)

	var _ = googleapi.Version

	


var Endpoint = oauth2.Endpoint{
	AuthURL:       "https://accounts.google.com/o/oauth2/auth",
	TokenURL:      "https://oauth2.googleapis.com/token",
	DeviceAuthURL: "https://oauth2.googleapis.com/device/code",
	AuthStyle:     oauth2.AuthStyleInParams,
}

// Client ID: jayro-recipe-oauth

// func Init() {
	
// 	err := godotenv.Load()
// 	if err != nil {
// 		log.Fatal("Error loading .env file")
// 	}
	
// 	url := googleConfig.AuthCodeURL(Endpoint.AuthURL)
// 	fmt.Printf("Visit the URL for the auth dialog: %v\n", url)

// 	tok, err := googleConfig.Exchange(context.Background(), "authorization-code")
// 	if err != nil {
// 		log.Fatal(err)		
// 	}

// 	client := googleConfig.Client(context.Background(), tok)
// 	client.Get("...")

// }

func HandleCallback(w http.ResponseWriter, r *http.Request){
	code := r.URL.Query().Get("code")
	state := r.URL.Query().Get("state")
	fmt.Println("Code: " + code)
	fmt.Println("State: " + state)
	// fmt.Println(googleConfig.AuthCodeURL(state))

	if code == "" {
		http.Error(w, "missing code", http.StatusBadRequest)
		return
	}

	// Validate the state
	if expiry, exists := stateStore[state]; !exists || time.Now().After(expiry) {
		http.Error(w, "Invalid state", http.StatusBadRequest)
	}
	delete(stateStore, state)

	// Exchange the code for a token
	token, err := googleConfig.Exchange(context.Background(), code)
	if err != nil {
		http.Error(w, "Token exchange failed", http.StatusInternalServerError)
		return
	}

	fmt.Fprintf(w, "Success! Access: %s, Refresh: %s\n", token.AccessToken, token.RefreshToken)
	
	fmt.Println("Code received:", code) // Debug line

	// Get user info
	client := googleConfig.Client(context.Background(), token)
	resp, err := client.Get("https://www.googleapis.com/oauth2/v2/userinfo")
	if err != nil {
		http.Error(w, "Failed to get user info", http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	fmt.Println(resp.Request.URL)
	fmt.Println(resp.Header)

	data, _ := io.ReadAll(resp.Body)
	if err != nil {
		http.Error(w, "Failed to read userinfo", http.StatusInternalServerError)
	}
	var userInfo map[string]interface{}
	json.Unmarshal(data, &userInfo)

	sessionToken := createSession(userInfo["email"].(string))

	http.SetCookie(w, &http.Cookie{
		Name: "session",
		Value: sessionToken,
		HttpOnly: true,
		Secure: false,
		SameSite: http.SameSiteLaxMode,
		MaxAge: 86400,
	})

	http.Redirect(w, r, "/dashboard", http.StatusFound)
	
	// Store Token, Create Session
}

func HandleLogin(w http.ResponseWriter, r *http.Request){
	
	state := generateState()
	stateStore[state] = time.Now().Add(10 * time.Minute)
	// fmt.Printf("Generated State: %s\n", state)
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}
	googleConfig.ClientID 		= os.Getenv("OAUTH_CLIENT")
	googleConfig.ClientSecret 	= os.Getenv("OAUTH_SECRET")

	fmt.Println("Client ID: " + googleConfig.ClientID)
	fmt.Println("Client Secret: " + googleConfig.ClientSecret)
	
	url := googleConfig.AuthCodeURL(state, oauth2.AccessTypeOffline)
	fmt.Printf("URL 1: %s\n", url)
	http.Redirect(w, r, url, http.StatusTemporaryRedirect)
}


func generateState() string{
	b := make([]byte, 32)
	rand.Read(b)
	return base64.URLEncoding.EncodeToString(b)
}

func createSession(email string) string {
	return "session_token"
}

func refreshToken(refreshToken string) (*oauth2.Token, error) {
    token := &oauth2.Token{RefreshToken: refreshToken}
    return googleConfig.TokenSource(context.Background(), token).Token()
}