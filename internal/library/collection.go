package library

import (
	"net/http"
)

// listEntries сортирует игры по статусу и номеру. Пустой фильтр пропускает все записи.
func (service *Service) listEntries(request *http.Request) (any, error) {
	userID := request.PathValue("id")
	filters := request.URL.Query()
	return service.collection(userID, filters.Get("status"), filters.Get("favorite"))
}

// userStats считает игры, завершённые прохождения и часы одного пользователя.
func (service *Service) userStats(request *http.Request) (any, error) {
	return service.userStatistics(request.PathValue("id"))
}
