package api

import "net/http"

func (s *Server) favorites(w http.ResponseWriter, r *http.Request) {
	ids, err := s.db.List()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, ids)
}

func (s *Server) setFavorite(value bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := s.db.Set(r.PathValue("id"), value); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}
}
