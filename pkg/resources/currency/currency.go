package currency

import (
	"github.com/JoshGuarino/PokeGo/internal/cache"
	"github.com/JoshGuarino/PokeGo/internal/environment"
	"github.com/JoshGuarino/PokeGo/internal/logger"
	"github.com/JoshGuarino/PokeGo/internal/request"
	"github.com/JoshGuarino/PokeGo/pkg/models"
)

// Currency group endpoints
const (
	CurrencyEndpoint = "/currency/"
)

// Currency group interface
type ICurrency interface {
	GetCurrency(nameOrId string) (*models.Currency, error)
	GetCurrencyList(limit int, offset int) (*models.NamedResourceList, error)
	GetCurrencyURL() string
}

// Currency group struct
type Currency struct {
	Cache *cache.Cache
	Env   *environment.Environment
	Log   *logger.Logger
}

// Return an instance of Currency resource group struct
func NewCurrencyGroup() Currency {
	return Currency{
		Cache: cache.CACHE,
		Env:   environment.ENV,
		Log:   logger.LOG,
	}
}

// Return a single Currency resource by name or ID
func (c Currency) GetCurrency(nameOrId string) (*models.Currency, error) {
	currency, err := request.GetResource[models.Currency](c.GetCurrencyURL() + nameOrId)
	if err != nil {
		return nil, err
	}
	return currency, nil
}

// Return a list of Currency resource
func (c Currency) GetCurrencyList(limit int, offset int) (*models.NamedResourceList, error) {
	currencyList, err := request.GetResourceList[models.NamedResourceList](c.GetCurrencyURL(), limit, offset)
	if err != nil {
		return nil, err
	}
	return currencyList, nil
}

// Return the Currency resource URL
func (c Currency) GetCurrencyURL() string {
	return c.Env.URL() + CurrencyEndpoint
}
