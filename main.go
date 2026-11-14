package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
)

type ErrorResponseData struct {
	Error  string `json:"error"`
	Status string `json:"status"`
}

type IntentUrlResponseData struct {
	Url    string `json:"url"`
	Status string `json:"status"`
}

func main() {
	// Hello!
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Hello! I am twitter intent api!\nPlease refer to /docs to access the documentation.")
	})

	// ドキュメント
	http.HandleFunc("/docs", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "https://github.com/NukoServer-Dev/TwitterIntentAPI", 302)
	})

	// Pong!
	http.HandleFunc("/api/ping", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Pong!")
	})

	// ツイートへリダイレクト
	http.HandleFunc("/tweet", func(w http.ResponseWriter, r *http.Request) {
		text := r.FormValue("text")

		if text == "" {
			w.Header().Set("Content-Type", "application/json")
			data := ErrorResponseData{
				Error:  "The text parameter has not been specified.",
				Status: "error",
			}

			if err := json.NewEncoder(w).Encode(data); err != nil {
				http.Error(w, "InternalServerError", http.StatusInternalServerError)
			}
			return
		}

		log.Println("GET [" + r.RemoteAddr + "] /tweet?text=" + url.QueryEscape(text))

		http.Redirect(w, r, "https://x.com/intent/tweet?text="+url.QueryEscape(text), 302)
	})

	// リツイートへリダイレクト
	http.HandleFunc("/retweet", func(w http.ResponseWriter, r *http.Request) {
		tweet_id := r.FormValue("tweet_id")
		if tweet_id == "" {
			w.Header().Set("Content-Type", "application/json")
			data := ErrorResponseData{
				Error:  "The tweet_id parameter has not been specified.",
				Status: "error",
			}

			if err := json.NewEncoder(w).Encode(data); err != nil {
				http.Error(w, "InternalServerError", http.StatusInternalServerError)
			}
			return
		}

		log.Println("GET [" + r.RemoteAddr + "] /retweet?tweet_id=" + url.QueryEscape(tweet_id))

		http.Redirect(w, r, "https://x.com/intent/retweet?tweet_id="+url.QueryEscape(tweet_id), 302)
	})

	// いいねへリダイレクト
	http.HandleFunc("/like", func(w http.ResponseWriter, r *http.Request) {
		tweet_id := r.FormValue("tweet_id")
		if tweet_id == "" {
			w.Header().Set("Content-Type", "application/json")
			data := ErrorResponseData{
				Error:  "The tweet_id parameter has not been specified.",
				Status: "error",
			}

			if err := json.NewEncoder(w).Encode(data); err != nil {
				http.Error(w, "InternalServerError", http.StatusInternalServerError)
			}
			return
		}

		log.Println("GET [" + r.RemoteAddr + "] /like?tweet_id=" + url.QueryEscape(tweet_id))

		http.Redirect(w, r, "https://x.com/intent/like?tweet_id="+url.QueryEscape(tweet_id), 302)
	})

	// ユーザーへリダイレクト
	http.HandleFunc("/user", func(w http.ResponseWriter, r *http.Request) {
		user_id := r.FormValue("user_id")
		if user_id == "" {
			w.Header().Set("Content-Type", "application/json")
			data := ErrorResponseData{
				Error:  "The user_id parameter has not been specified.",
				Status: "error",
			}

			if err := json.NewEncoder(w).Encode(data); err != nil {
				http.Error(w, "InternalServerError", http.StatusInternalServerError)
			}
			return
		}

		log.Println("GET [" + r.RemoteAddr + "] /user?user_id=" + url.QueryEscape(user_id))

		http.Redirect(w, r, "https://x.com/intent/user?user_id="+url.QueryEscape(user_id), 302)
	})

	// ツイートのURLを返す
	http.HandleFunc("/api/tweet", func(w http.ResponseWriter, r *http.Request) {
		text := r.FormValue("text")

		w.Header().Set("Content-Type", "application/json")

		if text == "" {
			data := ErrorResponseData{
				Error:  "The text parameter has not been specified.",
				Status: "error",
			}

			if err := json.NewEncoder(w).Encode(data); err != nil {
				http.Error(w, "InternalServerError", http.StatusInternalServerError)
			}
			return
		}

		log.Println("GET [" + r.RemoteAddr + "] /api/tweet?text=" + url.QueryEscape(text))

		if err := json.NewEncoder(w).Encode(IntentUrlResponseData{
			Url:    "https://x.com/intent/tweet?text=" + url.QueryEscape(text),
			Status: "Ok",
		}); err != nil {
			http.Error(w, "InternalServerError", http.StatusInternalServerError)
		}
	})

	// リツイートのURLを返す
	http.HandleFunc("/api/retweet", func(w http.ResponseWriter, r *http.Request) {
		tweet_id := r.FormValue("tweet_id")

		w.Header().Set("Content-Type", "application/json")

		if tweet_id == "" {
			data := ErrorResponseData{
				Error:  "The tweet_id parameter has not been specified.",
				Status: "error",
			}

			if err := json.NewEncoder(w).Encode(data); err != nil {
				http.Error(w, "InternalServerError", http.StatusInternalServerError)
			}
			return
		}

		log.Println("GET [" + r.RemoteAddr + "] /api/retweet?tweet_id=" + url.QueryEscape(tweet_id))

		if err := json.NewEncoder(w).Encode(IntentUrlResponseData{
			Url:    "https://x.com/intent/retweet?tweet_id=" + url.QueryEscape(tweet_id),
			Status: "Ok",
		}); err != nil {
			http.Error(w, "InternalServerError", http.StatusInternalServerError)
		}
	})

	// いいねのURLを返す
	http.HandleFunc("/api/like", func(w http.ResponseWriter, r *http.Request) {
		tweet_id := r.FormValue("tweet_id")

		w.Header().Set("Content-Type", "application/json")

		if tweet_id == "" {
			data := ErrorResponseData{
				Error:  "The tweet_id parameter has not been specified.",
				Status: "error",
			}

			if err := json.NewEncoder(w).Encode(data); err != nil {
				http.Error(w, "InternalServerError", http.StatusInternalServerError)
			}
			return
		}

		log.Println("GET [" + r.RemoteAddr + "] /api/like?tweet_id=" + url.QueryEscape(tweet_id))

		if err := json.NewEncoder(w).Encode(IntentUrlResponseData{
			Url:    "https://x.com/intent/like?tweet_id=" + url.QueryEscape(tweet_id),
			Status: "Ok",
		}); err != nil {
			http.Error(w, "InternalServerError", http.StatusInternalServerError)
		}
	})

	// ユーザーのURLを返す
	http.HandleFunc("/api/user", func(w http.ResponseWriter, r *http.Request) {
		user_id := r.FormValue("user_id")

		w.Header().Set("Content-Type", "application/json")

		if user_id == "" {
			data := ErrorResponseData{
				Error:  "The user_id parameter has not been specified.",
				Status: "error",
			}

			if err := json.NewEncoder(w).Encode(data); err != nil {
				http.Error(w, "InternalServerError", http.StatusInternalServerError)
			}
			return
		}

		log.Println("GET [" + r.RemoteAddr + "] /api/user?user_id=" + url.QueryEscape(user_id))

		if err := json.NewEncoder(w).Encode(IntentUrlResponseData{
			Url:    "https://x.com/intent/user?user_id=" + url.QueryEscape(user_id),
			Status: "Ok",
		}); err != nil {
			http.Error(w, "InternalServerError", http.StatusInternalServerError)
		}
	})

	fmt.Println("Server starting at http://localhost:3000")
	err := http.ListenAndServe("0.0.0.0:3000", nil)
	if err != nil {
		fmt.Printf("Server failed: %s\n", err)
	}
}
