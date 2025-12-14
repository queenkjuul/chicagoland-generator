package main

import (
	"encoding/json"
	"flag"
	"log"
	"math/rand"
	"net/http"
	"os"
	"strings"
)

func main() {
	address := flag.String("address", ":8080", "Address the server will listen on (default :8080)")
	tls := flag.Bool("tls", false, "enable TLS (must provide cert.pem and key.pem)")
	cert := flag.String("cert", "cert.pem", "path to cert.pem (default ./cert.pem)")
	key := flag.String("key", "key.pem", "path to key.pem (default ./key.pem)")
	flag.Parse()

	mux := http.NewServeMux()

	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		firsts, err := getArrayOfStringsFromFile("firsts.txt")
		if err != nil {
			errorResponse(w, err)
			return
		}
		seconds, err := getArrayOfStringsFromFile("seconds.txt")
		if err != nil {
			errorResponse(w, err)
			return
		}

		var first int = rand.Intn(len(firsts))
		var second int = rand.Intn(len(seconds))
		word := firsts[first] + seconds[second]

		json.NewEncoder(w).Encode(word)
	})

	if *tls {
		log.Println("Server listening on " + *address + " (TLS)")
		log.Fatal(http.ListenAndServeTLS(*address, *cert, *key, mux))
	} else {
		log.Println("Server listening on " + *address)
		log.Fatal(http.ListenAndServe(*address, mux))
	}
}

func getArrayOfStringsFromFile(filePath string) ([]string, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}
	str := string(data)
	str = strings.Trim(str, " \n")
	return strings.Split(str, "\n"), nil
}

func errorResponse(w http.ResponseWriter, e error) {
	http.Error(w, e.Error(), 500)
}
