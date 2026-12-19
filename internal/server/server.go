package server

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/Aiden132/PokeMMORouteTracker/internal/pokemon"
	"github.com/Aiden132/PokeMMORouteTracker/internal/storage"
)

type Server struct {
    Logger          *slog.Logger
    HTTP            *http.Server
    GetCurrentRoute func() (string, []pokemon.PokemonEncounters)
    GetAllPokemon   func() []pokemon.Pokemon
    CaughtStore     *storage.CaughtStore
}

type currentRouteResponse struct {
	Route   string                 `json:"route"`
	Pokemon []routePokemonResponse `json:"pokemon"`
}

type routePokemonResponse struct {
	ID         int                `json:"id"`
	Name       string             `json:"name"`
	CatchRate  int                `json:"catch_rate"`
	Types      []string           `json:"types"`
	Sprite     string             `json:"sprite"`
	Caught     bool               `json:"caught"`
	Encounters []pokemon.Location `json:"encounters"`
}

type caughtResponse struct {
	Caught []int `json:"caught"`
}

type updateCaughtRequest struct {
	ID int `json:"id"`
}

func New(port int, logger *slog.Logger) *Server {
	s := &Server{
		Logger: logger,
	}

	mux := http.NewServeMux()

	// Serve dashboard HTML.
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}

		http.ServeFile(w, r, "web/templates/index.html")
	})

	// Static files.
	mux.Handle("/static/", http.StripPrefix(
		"/static/",
		http.FileServer(http.Dir("web/static")),
	))

	// Pokémon sprites.
	mux.Handle("/sprites/", http.StripPrefix(
		"/sprites/",
		http.FileServer(http.Dir("data/monstericons")),
	))

	// Health check.
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("OK"))
	})

	// Current route and Pokémon encounters.
	mux.HandleFunc("/api/current-route", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		if s.GetCurrentRoute == nil {
			http.Error(w, "Route data unavailable", http.StatusServiceUnavailable)
			return
		}

		route, encounters := s.GetCurrentRoute()

		response := currentRouteResponse{
			Route:   route,
			Pokemon: make([]routePokemonResponse, 0, len(encounters)),
		}

		for _, entry := range encounters {
			response.Pokemon = append(response.Pokemon, routePokemonResponse{
				ID:         entry.Pokemon.ID,
				Name:       entry.Pokemon.Name,
				CatchRate:  entry.Pokemon.CatchRate,
				Types:      entry.Pokemon.Types,
				Sprite:     pokemon.GetPokemonSprite(entry.Pokemon, "male", false),
				Caught:     s.CaughtStore != nil && s.CaughtStore.IsCaught(entry.Pokemon.ID),
				Encounters: entry.Encounters,
			})
		}

		writeJSON(w, response)
	})

	// Retrieve all caught Pokémon.
	mux.HandleFunc("/api/caught", func(w http.ResponseWriter, r *http.Request) {
		if s.CaughtStore == nil {
			http.Error(w, "Caught storage unavailable", http.StatusServiceUnavailable)
			return
		}

		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		writeJSON(w, caughtResponse{
			Caught: s.CaughtStore.GetAll(),
		})
	})


	// Retrieve all Pokemon for the Pokedex.
	mux.HandleFunc("/api/pokemon", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		if s.GetAllPokemon == nil {
			http.Error(w, "Pokemon data unavailable", http.StatusServiceUnavailable)
			return
		}

		allPokemon := s.GetAllPokemon()

		type pokemonResponse struct {
			ID        int      `json:"id"`
			Name      string   `json:"name"`
			Types     []string `json:"types"`
			Sprite    string   `json:"sprite"`
			CatchRate int      `json:"catch_rate"`
			Caught    bool     `json:"caught"`
		}

		response := make([]pokemonResponse, 0, len(allPokemon))

		for _, entry := range allPokemon {
			response = append(response, pokemonResponse{
				ID:        entry.ID,
				Name:      entry.Name,
				Types:     entry.Types,
				Sprite:    pokemon.GetPokemonSprite(entry, "male", false),
				CatchRate: entry.CatchRate,
				Caught:    s.CaughtStore != nil && s.CaughtStore.IsCaught(entry.ID),
			})
		}

		writeJSON(w, response)
	})


	// Mark a Pokémon as caught or uncaught.
	mux.HandleFunc("/api/caught/", func(w http.ResponseWriter, r *http.Request) {
		if s.CaughtStore == nil {
			http.Error(w, "Caught storage unavailable", http.StatusServiceUnavailable)
			return
		}

		if r.Method != http.MethodPost && r.Method != http.MethodDelete {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		idText := r.PathValue("id")
		if idText == "" {
			idText = r.URL.Path[len("/api/caught/"):]
		}

		id, err := strconv.Atoi(idText)
		if err != nil || id <= 0 {
			http.Error(w, "Invalid Pokémon ID", http.StatusBadRequest)
			return
		}

		caught := r.Method == http.MethodPost

		if err := s.CaughtStore.SetCaught(id, caught); err != nil {
			logger.Error("Failed to update caught Pokémon", "id", id, "error", err)
			http.Error(w, "Failed to update caught Pokémon", http.StatusInternalServerError)
			return
		}

		writeJSON(w, map[string]any{
			"id":     id,
			"caught": caught,
		})
	})

	s.HTTP = &http.Server{
		Addr:    ":" + strconv.Itoa(port),
		Handler: mux,
	}

	return s
}

func writeJSON(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(data); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
	}
}

func (s *Server) Start() error {
	s.Logger.Info("Starting HTTP server", "address", s.HTTP.Addr)

	if err := s.HTTP.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return err
	}

	return nil
}
