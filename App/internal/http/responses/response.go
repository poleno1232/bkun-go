package responses

import "App/internal/models"

func MapPage[TModel any, TResp any](page models.Page[TModel], mapper func(*TModel) TResp) models.Page[TResp] {
	items := make([]TResp, 0, len(page.Items))
	for i := range page.Items {
		items = append(items, mapper(&page.Items[i]))
	}

	return models.Page[TResp]{
		Items:      items,
		Total:      page.Total,
		Limit:      page.Limit,
		Offset:     page.Offset,
		TotalPages: page.TotalPages,
		HasNext:    page.HasNext,
	}
}

func MapResponse[TModel any, TResp any](model *TModel, mapper func(*TModel) TResp) *TResp {
	if mapper == nil {
		return nil
	}
	return new(mapper(model))
}
