# [Currency Group](https://pokeapi.co/docs/v2)

The following are the resources available in the Currency group of the [PokeAPI](https://pokeapi.co/).

## [Currency](https://pokeapi.co/docs/v2)

##### Get single Currency resource by name or ID:

```go
// Main client example with ID
currency, err := client.Currency.GetCurrency("1")

// Individual resource group example with Name
currency, err := currencyGroup.GetCurrency("poke-dollar")
```

##### Get list of Currency resource:

```go
// Main client example returning first page of 20 results
currencyList, err := client.Currency.GetCurrencyList(limit, offset)

// Individual resource group example returning second page of 20 results
currencyList, err := currencyGroup.GetCurrencyList(limit, offset)
```

##### Get URL for Currency resource:
```go
// Main client example
currencyURL := client.Currency.GetCurrencyURL()

// Individual resource group example
currencyURL := currencyGroup.GetCurrencyURL()
```
