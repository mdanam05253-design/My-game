package main

import (
	"fmt"
	"net/http"
	"os"
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<!DOCTYPE html><html><head><meta name="viewport" content="width=device-width,initial-scale=1"><title>Tap Coin Game</title><style>body{text-align:center;font-family:sans-serif;background:#111;color:white}h1{font-size:50px}#coin{font-size:120px;cursor:pointer}button{padding:15px 30px;font-size:20px;background:gold;border:none;border-radius:20px}</style></head><body><h1>🪙 TAP COIN</h1><p>Coin: <span id="c">0</span></p><div id="coin" onclick="tap()">🪙</div><br><br><button onclick="tap()">TAP TO EARN</button><p>বন্ধুদের পাঠাও, যে বেশি কয়েন পাবে সে জিতবে!</p><script>let c=localStorage.getItem('coin')||0;c=parseInt(c);document.getElementById('c').innerText=c;function tap(){c++;document.getElementById('c').innerText=c;localStorage.setItem('coin',c);}</script></body></html>`)
	})
	port := os.Getenv("PORT")
	if port == "" {
		port = "10000"
	}
	http.ListenAndServe(":"+port, nil)
}
