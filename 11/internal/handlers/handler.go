package handlers

type Handlers struct {
	ProductHandler *ProductHandler
}

func NewHandlers(
	productHandler *ProductHandler,
) *Handlers {
	return &Handlers{
		ProductHandler: productHandler,
	}
}
