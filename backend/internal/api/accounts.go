package api

import (
	"log"
	"net/http"
	"github.com/tusharsoni3/drivepool/backend/internal/models"
)

func (s *Server) listAccounts(w http.ResponseWriter,r *http.Request){
	accounts := []models.ProviderAccount{}
	err := s.db.WithContext(r.Context()).Order("email").Find(&accounts).Error
	if err != nil {
		log.Printf("ListAccounts: Query failed : %v",err)
		writeError(w,http.StatusInternalServerError,"Could not load accounts")
		return
	}
	writeJSON(w,http.StatusOK,accounts)
}