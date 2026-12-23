package main

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"time"
)

func main() {
	// target, err := url.Parse("https://api.example.com")
	// if err != nil {
	// 	log.Fatal(err)
	// }

	upstreamURL := os.Getenv("UPSTREAM_URL")

	if upstreamURL == "" {
	    log.Fatal("UPSTREAM_URL environment variable is required")
	}
	
	target, err := url.Parse(upstreamURL)
	if err != nil {
	    log.Fatal("Invalid UPSTREAM_URL: ", err)
	}

	proxy := httputil.NewSingleHostReverseProxy(target)

	proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		log.Printf("[PROXY ERROR] %s %s: %v", r.Method, r.URL, err)
		http.Error(w, "Upstream server error", http.StatusBadGateway)
	}

	// Log actual upstream request.
	originalDirector := proxy.Director

	proxy.Director = func(req *http.Request) {
		originalDirector(req)

		// Important: Set the actual upstream Host header.
		req.Host = target.Host

		log.Printf(
			"\n========== UPSTREAM REQUEST ==========\n"+
				"Method: %s\n"+
				"URL: %s\n"+
				"Host: %s\n"+
				"=====================================",
			req.Method,
			req.URL.String(),
			req.Host,
		)
	}

	// Log actual backend response.
	proxy.ModifyResponse = func(resp *http.Response) error {
		log.Printf(
			"\n========== UPSTREAM RESPONSE ==========\n"+
				"Status: %s\n"+
				"Status Code: %d\n"+
				"Headers: %+v\n"+
				"======================================",
			resp.Status,
			resp.StatusCode,
			resp.Header,
		)

		// resp.Header.Set(
		// 	"Access-Control-Allow-Origin",
		// 	"https://your-project.web.app",
		// )
		resp.Header.Set(
			"Access-Control-Allow-Methods",
			"GET, POST, PUT, DELETE, OPTIONS, PATCH",
		)
		resp.Header.Set(
			"Access-Control-Allow-Headers",
			"Authorization, Content-Type",
		)
		resp.Header.Set(
			"Access-Control-Allow-Credentials",
			"true",
		)

		return nil
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		log.Printf(
			"\n========== INCOMING REQUEST ==========\n"+
				"Method: %s\n"+
				"URL: %s\n"+
				"Remote Address: %s\n"+
				"Headers: %+v\n"+
				"=====================================",
			r.Method,
			r.URL.String(),
			r.RemoteAddr,
			r.Header,
		)

		// w.Header().Set(
		// 	"Access-Control-Allow-Origin",
		// 	"https://your-project.web.app",
		// )
		w.Header().Set(
			"Access-Control-Allow-Methods",
			"GET, POST, PUT, DELETE, OPTIONS, PATCH",
		)
		w.Header().Set(
			"Access-Control-Allow-Headers",
			"Authorization, Content-Type",
		)
		w.Header().Set(
			"Access-Control-Allow-Credentials",
			"true",
		)

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			log.Printf("[PREFLIGHT] OPTIONS handled locally | %s", r.URL)
			return
		}

		proxy.ServeHTTP(w, r)

		log.Printf(
			"[COMPLETED] %s %s | Duration: %v",
			r.Method,
			r.URL,
			time.Since(start),
		)
	})

	// log.Println("Proxy listening on :8090")
	// log.Fatal(http.ListenAndServe(":8090", nil))
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Println("Proxy listening on :" + port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
