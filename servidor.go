package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func escreveJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v)
}

func erroJSON(w http.ResponseWriter, status int, msg string) {
	escreveJSON(w, status, map[string]string{"erro": msg})
}

func decodifica(w http.ResponseWriter, r *http.Request, destino any) bool {
	corpo, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil || len(corpo) == 0 {
		erroJSON(w, http.StatusBadRequest, "corpo JSON vazio ou ilegível")
		return false
	}
	dec := json.Unmarshal(corpo, destino)
	if dec != nil {
		erroJSON(w, http.StatusBadRequest, "JSON inválido: "+dec.Error())
		return false
	}
	return true
}

func novoMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			erroJSON(w, http.StatusNotFound, "página não encontrada nesta caderneta")
			return
		}
		if r.Method != http.MethodGet {
			erroJSON(w, http.StatusMethodNotAllowed, "use GET")
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, paginaHTML)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			erroJSON(w, http.StatusMethodNotAllowed, "use GET")
			return
		}
		escreveJSON(w, http.StatusOK, map[string]any{"ok": true, "agente": "ARA 479 Juros", "porta": 4790})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			erroJSON(w, http.StatusMethodNotAllowed, "use GET")
			return
		}
		escreveJSON(w, http.StatusOK, Demo())
	})
	post := func(caminho string, fn func(w http.ResponseWriter, r *http.Request)) {
		mux.HandleFunc(caminho, func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost {
				erroJSON(w, http.StatusMethodNotAllowed, "use POST")
				return
			}
			fn(w, r)
		})
	}
	post("/api/composto", func(w http.ResponseWriter, r *http.Request) {
		var e EntradaComposto
		if !decodifica(w, r, &e) {
			return
		}
		res, err := Composto(e)
		if err != nil {
			erroJSON(w, http.StatusBadRequest, err.Error())
			return
		}
		escreveJSON(w, http.StatusOK, res)
	})
	fin := func(calc func(EntradaFinanciamento) (ResultadoFinanciamento, error)) func(http.ResponseWriter, *http.Request) {
		return func(w http.ResponseWriter, r *http.Request) {
			var e EntradaFinanciamento
			if !decodifica(w, r, &e) {
				return
			}
			res, err := calc(e)
			if err != nil {
				erroJSON(w, http.StatusBadRequest, err.Error())
				return
			}
			escreveJSON(w, http.StatusOK, res)
		}
	}
	post("/api/price", fin(Price))
	post("/api/sac", fin(SAC))
	post("/api/comparar", func(w http.ResponseWriter, r *http.Request) {
		var e EntradaFinanciamento
		if !decodifica(w, r, &e) {
			return
		}
		res, err := Comparar(e)
		if err != nil {
			erroJSON(w, http.StatusBadRequest, err.Error())
			return
		}
		escreveJSON(w, http.StatusOK, res)
	})
	return mux
}

func serve(porta int) error {
	endereco := fmt.Sprintf("127.0.0.1:%d", porta)
	fmt.Printf("ARA 479 Juros — caderneta aberta em http://%s (só nesta máquina, Ctrl+C fecha)\n", endereco)
	return http.ListenAndServe(endereco, novoMux())
}
