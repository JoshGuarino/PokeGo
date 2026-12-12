package currency

import (
	"testing"

	"github.com/JoshGuarino/PokeGo/internal/environment"
	"github.com/JoshGuarino/PokeGo/pkg/models"
	"github.com/stretchr/testify/assert"
)

var currency ICurrency = NewCurrencyGroup()
var url string = environment.ENV.URL()

func TestNewCurrencyGroup(t *testing.T) {
	currency := NewCurrencyGroup()
	assert.IsType(t, Currency{}, currency, "Expected Currency instance to be returned")
}

func TestGetCurrency(t *testing.T) {
	rById, _ := currency.GetCurrency("1")
	rByName, _ := currency.GetCurrency("poke-dollar")
	_, err := currency.GetCurrency("test")
	assert.Equal(t, 1, rById.ID, "Unexpected ID for Currency resource")
	assert.Equal(t, "poke-dollar", rByName.Name, "Unexpected name for Currency resource")
	assert.Error(t, err, "Expected an error to be thrown.")
	assert.IsType(t, &models.Currency{}, rById, "Expected Currency instance to be returned")
}

func TestGetCurrencyList(t *testing.T) {
	rList, _ := currency.GetCurrencyList(20, 0)
	rPage, _ := currency.GetCurrencyList(1, 1)
	assert.Equal(t, "poke-dollar", rList.Results[0].Name, "Unexpected Name for Currency resource")
	assert.Equal(t, "coin", rPage.Results[0].Name, "Unexpected Name for Currency resource")
	assert.Equal(t, 1, len(rPage.Results), "Unexpected number of results returned")
	assert.IsType(t, &models.NamedResourceList{}, rList, "Expected NamedResourceList instance to be returned")
}

func TestGetCurrencyURL(t *testing.T) {
	currencyURL := currency.GetCurrencyURL()
	assert.Equal(t, url+CurrencyEndpoint, currencyURL, "Unexpected Currency resource URL")
	assert.IsType(t, "", currencyURL, "Expected Currency resource URL to be a string")
}
