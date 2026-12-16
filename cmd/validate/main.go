// Validate the PokeGo data models against the live PokeAPI.
//
// The validator performs three checks:
//
//  1. Manifest — live API root endpoint keys diffed against the keys
//     derived from the models.Root struct, and the root decoded strictly.
//  2. Coverage — every modeled endpoint must have a sample, and every
//     sample must reference a modeled endpoint.
//  3. Samples — one sample per endpoint, strict decoded so any field the
//     API returns that the models do not define is an error, and reverse
//     diffed so any field the models define that the API no longer
//     returns is an error.
//
// Results are written to drift-report.json, stamped with the deployment
// metadata of the PokeAPI that produced them, and the process exits
// non-zero on any drift or error.
//
// Known limitation: samples are uniform /1 fetches, so a field that only
// exists on some resources can slip a run until it spreads.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"reflect"
	"slices"
	"sort"
	"text/tabwriter"
	"time"

	"github.com/JoshGuarino/PokeGo/internal/environment"
	"github.com/JoshGuarino/PokeGo/pkg/models"
)

// Check result status
type status string

const (
	statusOK    status = "ok"
	statusDrift status = "drift"
	statusError status = "error"
)

// Result is the outcome of a single check
type result struct {
	Endpoint string `json:"endpoint"`
	Status   status `json:"status"`
	Error    string `json:"error"`
}

// Report is the drift-report.json document
type report struct {
	Timestamp string       `json:"timestamp"`
	BaseURL   string       `json:"base_url"`
	Deploy    *models.Meta `json:"deploy"`
	Results   []result     `json:"results"`
	Summary   summary      `json:"summary"`
}

// Summary counts each check outcome
type summary struct {
	Total  int `json:"total"`
	Drift  int `json:"drift"`
	Errors int `json:"errors"`
}

// Samples maps each modeled endpoint to the model checked against it
var samples = map[string]any{
	"ability":                   &models.Ability{},
	"berry":                     &models.Berry{},
	"berry-firmness":            &models.BerryFirmness{},
	"berry-flavor":              &models.BerryFlavor{},
	"characteristic":            &models.Characteristic{},
	"contest-effect":            &models.ContestEffect{},
	"contest-type":              &models.ContestType{},
	"currency":                  &models.Currency{},
	"egg-group":                 &models.EggGroup{},
	"encounter-condition":       &models.EncounterCondition{},
	"encounter-condition-value": &models.EncounterConditionValue{},
	"encounter-method":          &models.EncounterMethod{},
	"evolution-chain":           &models.EvolutionChain{},
	"evolution-trigger":         &models.EvolutionTrigger{},
	"evolution-variable":        &models.EvolutionVariable{},
	"gender":                    &models.Gender{},
	"generation":                &models.Generation{},
	"growth-rate":               &models.GrowthRate{},
	"item":                      &models.Item{},
	"item-attribute":            &models.ItemAttribute{},
	"item-category":             &models.ItemCategory{},
	"item-fling-effect":         &models.ItemFlingEffect{},
	"item-pocket":               &models.ItemPocket{},
	"language":                  &models.Language{},
	"location":                  &models.Location{},
	"location-area":             &models.LocationArea{},
	"machine":                   &models.Machine{},
	"meta":                      &models.Meta{},
	"move":                      &models.Move{},
	"move-ailment":              &models.MoveAilment{},
	"move-battle-style":         &models.MoveBattleStyle{},
	"move-category":             &models.MoveCategory{},
	"move-damage-class":         &models.MoveDamageClass{},
	"move-learn-method":         &models.MoveLearnMethod{},
	"move-target":               &models.MoveTarget{},
	"nature":                    &models.Nature{},
	"pal-park-area":             &models.PalParkArea{},
	"pokeathlon-stat":           &models.PokeathlonStat{},
	"pokedex":                   &models.Pokedex{},
	"pokemon":                   &models.Pokemon{},
	"pokemon-color":             &models.PokemonColor{},
	"pokemon-form":              &models.PokemonForm{},
	"pokemon-habitat":           &models.PokemonHabitat{},
	"pokemon-shape":             &models.PokemonShape{},
	"pokemon-species":           &models.PokemonSpecies{},
	"region":                    &models.Region{},
	"stat":                      &models.Stat{},
	"super-contest-effect":      &models.SuperContestEffect{},
	"type":                      &models.Type{},
	"version":                   &models.Version{},
	"version-group":             &models.VersionGroup{},
}

// Fetch deployment metadata from the meta endpoint
func getDeploy(client *http.Client, baseURL string) (*models.Meta, error) {
	meta := &models.Meta{}
	body, err := fetch(client, baseURL+"meta")
	if err != nil {
		return meta, err
	}
	return meta, json.Unmarshal(body, meta)
}

// Endpoints the models define, derived from the Root struct tags —
// the reference the live API is diffed against
func modeledEndpoints() map[string]bool {
	modeled := make(map[string]bool)
	t := reflect.TypeOf(models.Root{})
	for i := 0; i < t.NumField(); i++ {
		if tag := t.Field(i).Tag.Get("json"); tag != "" {
			modeled[tag] = true
		}
	}
	return modeled
}

// Check 1: the manifest — diff live root endpoint keys against the model,
// and strict decode the root itself, from a single fetch
func checkManifest(client *http.Client, baseURL string, modeled map[string]bool) []result {
	var results []result

	// Live endpoint keys from the API root
	body, err := fetch(client, baseURL)
	if err != nil {
		return []result{{Endpoint: "manifest", Status: statusError, Error: err.Error()}}
	}
	keys := make(map[string]any)
	if err := json.Unmarshal(body, &keys); err != nil {
		return []result{{Endpoint: "manifest", Status: statusError, Error: err.Error()}}
	}
	live := make(map[string]bool)
	for key := range keys {
		live[key] = true
	}

	// Any live key the models do not know about, and vice versa
	for key := range live {
		if !modeled[key] {
			results = append(results, result{Endpoint: "manifest", Status: statusDrift,
				Error: fmt.Sprintf("live API endpoint %q is not defined in models.Root", key)})
		}
	}
	for key := range modeled {
		if !live[key] {
			results = append(results, result{Endpoint: "manifest", Status: statusDrift,
				Error: fmt.Sprintf("models.Root endpoint %q is no longer served by the API", key)})
		}
	}

	// Strict decode of the root itself, from the same body
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&models.Root{}); err != nil {
		results = append(results, result{Endpoint: "manifest", Status: statusDrift, Error: err.Error()})
	}
	return results
}

// Check 2: every modeled endpoint must have a sample, and vice versa
func checkCoverage(modeled map[string]bool) []result {
	var results []result

	// Samples that do not correspond to a modeled endpoint
	for endpoint := range samples {
		if !modeled[endpoint] {
			results = append(results, result{Endpoint: "coverage", Status: statusDrift,
				Error: fmt.Sprintf("sample %q does not correspond to a modeled endpoint", endpoint)})
		}
	}

	// Modeled endpoints without a sample
	for endpoint := range modeled {
		if _, ok := samples[endpoint]; !ok {
			results = append(results, result{Endpoint: "coverage", Status: statusDrift,
				Error: fmt.Sprintf("modeled endpoint %q has no sample", endpoint)})
		}
	}
	return results
}

// Check 3: fetch a sample per endpoint, strict decode it into its model,
// and reverse diff the returned keys against the model
func checkSamples(client *http.Client, baseURL string) []result {
	var results []result

	// Sorted for stable output
	endpoints := make([]string, 0, len(samples))
	for endpoint := range samples {
		endpoints = append(endpoints, endpoint)
	}
	sort.Strings(endpoints)

	for _, endpoint := range endpoints {
		target := samples[endpoint]

		// Fetch the sample — meta is a singleton with no id
		sample := endpoint + "/1"
		if endpoint == "meta" {
			sample = endpoint
		}
		body, err := fetch(client, baseURL+sample)
		if err != nil {
			results = append(results, result{Endpoint: endpoint, Status: statusError, Error: err.Error()})
			continue
		}

		// Strict decode — catches fields the API returns that the model does not define
		dec := json.NewDecoder(bytes.NewReader(body))
		dec.DisallowUnknownFields()
		if err := dec.Decode(target); err != nil {
			results = append(results, result{Endpoint: endpoint, Status: statusDrift, Error: err.Error()})
			continue
		}

		// Reverse diff — catches fields the model defines that the API no longer returns
		keys := make(map[string]any)
		if err := json.Unmarshal(body, &keys); err != nil {
			results = append(results, result{Endpoint: endpoint, Status: statusError, Error: err.Error()})
			continue
		}
		drift := false
		model := reflect.TypeOf(target).Elem()
		for i := 0; i < model.NumField(); i++ {
			key := model.Field(i).Tag.Get("json")
			if _, ok := keys[key]; !ok {
				drift = true
				results = append(results, result{Endpoint: endpoint, Status: statusDrift,
					Error: fmt.Sprintf("field %q is no longer returned by the API", key)})
			}
		}

		// Record the passing check
		if !drift {
			results = append(results, result{Endpoint: endpoint, Status: statusOK})
		}
	}
	return results
}

// Tally the check outcomes
func tally(results []result) summary {
	var s summary
	for _, res := range results {
		s.Total++
		if res.Status == statusDrift {
			s.Drift++
		}
		if res.Status == statusError {
			s.Errors++
		}
	}
	return s
}

// Sort results by endpoint for stable output
func sortResults(results []result) []result {
	sort.SliceStable(results, func(i, j int) bool { return results[i].Endpoint < results[j].Endpoint })
	return results
}

// Print the check results to stdout
func printResults(w io.Writer, baseURL string, deploy *models.Meta, results []result) {
	fmt.Fprintln(w, "PokeGo contract validation against", baseURL)
	if deploy == nil {
		fmt.Fprintln(w, "Deployed: unknown")
	} else {
		fmt.Fprintf(w, "Deployed: %s · hash %s\n", deploy.DeployDate, deploy.Hash)
	}

	tw := tabwriter.NewWriter(w, 2, 4, 3, ' ', 0)
	for _, res := range results {
		switch res.Status {
		case statusOK:
			fmt.Fprintf(tw, "  ✓\t%s\tok\n", res.Endpoint)
		case statusDrift:
			fmt.Fprintf(tw, "  ✗\t%s\t%s\n", res.Endpoint, res.Error)
		default:
			fmt.Fprintf(tw, "  ✗\t%s\terror: %s\n", res.Endpoint, res.Error)
		}
	}
	tw.Flush()

	t := tally(results)
	fmt.Fprintf(w, "\n%d checks · %d drift · %d errors\n", t.Total, t.Drift, t.Errors)
}

// Write the results to drift-report.json
func writeReport(baseURL string, deploy *models.Meta, results []result) error {
	data, err := json.MarshalIndent(report{
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		BaseURL:   baseURL,
		Deploy:    deploy,
		Results:   results,
		Summary:   tally(results),
	}, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile("drift-report.json", data, 0644)
}

// Make GET request and return the response body, retrying transient failures
func fetch(client *http.Client, url string) ([]byte, error) {
	var body []byte
	var err error
	for attempt := 0; attempt < 2; attempt++ {
		if attempt > 0 {
			time.Sleep(time.Second)
		}
		body, err = get(client, url)
		if err == nil {
			return body, nil
		}
	}
	return nil, err
}

// Make GET request and return the response body
func get(client *http.Client, url string) ([]byte, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "PokeGo-contract-validator")
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return nil, fmt.Errorf("request failed with status code %d", res.StatusCode)
	}
	return io.ReadAll(res.Body)
}

// Validate the models against the live API
func main() {
	// Normalize the base URL for direct path composition
	baseURL := environment.ENV.URL() + "/"
	client := &http.Client{Timeout: 30 * time.Second}

	// Deployment metadata first, so every finding is correlated to a deploy.
	// Non-fatal: nil deploy shows as unknown in the report.
	deploy, deployErr := getDeploy(client, baseURL)
	if deployErr != nil {
		deploy = nil
	}

	// Run the checks
	modeled := modeledEndpoints()
	manifest := checkManifest(client, baseURL, modeled)
	coverage := checkCoverage(modeled)
	samples := checkSamples(client, baseURL)
	results := sortResults(slices.Concat(manifest, coverage, samples))

	// Report the outcome
	printResults(os.Stdout, baseURL, deploy, results)
	if err := writeReport(baseURL, deploy, results); err != nil {
		fmt.Println("unable to write drift-report.json:", err)
		os.Exit(1)
	}

	// Exit non-zero on any drift or error
	if t := tally(results); t.Drift+t.Errors > 0 {
		os.Exit(1)
	}
}
