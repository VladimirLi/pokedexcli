package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
)

func commandMap(conf *config) error {
	nextUrl := conf.nextUrl
	if err := printLocations(nextUrl); err != nil {
		return err
	}

	if err := updateOffset(&conf.nextUrl, 20); err != nil {
		return err
	}
	if err := updateOffset(&conf.previousUrl, 20); err != nil {
		return err
	}

	return nil
}

func commandMapb(conf *config) error {
	prevUrl := conf.previousUrl
	values, err := url.ParseQuery(prevUrl)
	if err != nil {
		return err
	}

	offset, err := strconv.Atoi(values.Get("offset"))
	if err != nil {
		return err
	}
	if offset < 0 {
		fmt.Println("you're on the first page")
		return nil
	}
	printLocations(prevUrl)

	if err := updateOffset(&conf.nextUrl, -20); err != nil {
		return err
	}
	if err := updateOffset(&conf.previousUrl, -20); err != nil {
		return err
	}
	return nil
}

func printLocations(urlStr string) error {
	req, err := http.Get(urlStr)
	if err != nil {
		return err
	}
	defer req.Body.Close()
	if req.StatusCode != 200 {
		return errors.New("request failed")
	}

	type location struct {
		Name        string `json:"name"`
		LocationUrl string `json:"url"`
	}
	type responseBody struct {
		Results []location `json:"results"`
	}
	var responseData responseBody

	decoder := json.NewDecoder(req.Body)
	if err := decoder.Decode(&responseData); err != nil {
		return err
	}

	locations := responseData.Results
	for _, location := range locations {
		fmt.Println(location.Name)
	}
	return nil
}

func updateOffset(urlStr *string, offset int) error {

	u, err := url.Parse(*urlStr)
	values := u.Query()
	if err != nil {
		return err
	}

	currentOffset, err := strconv.Atoi(values.Get("offset"))
	if err != nil {
		return err
	}

	nextOffset := currentOffset + offset
	values.Set("offset", strconv.Itoa(nextOffset))
	u.RawQuery = values.Encode()
	*urlStr = u.String()
	return nil

}
