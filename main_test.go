package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
)

func TestGetChapterCardsFindsStudyModeWithoutFlag(t *testing.T) {
	requests := stubLanguageLab(t, map[string]string{
		"/api/GetSubMenus?parentID=1": `[{"Menu_ID":2,"MenuTitle":"Part 1"}]`,
		"/api/GetSubMenus?parentID=2": `[{"Menu_ID":3,"MenuTitle":"Flashcards: Study Mode"},{"Menu_ID":4,"MenuTitle":"Quiz"}]`,
		"/api/GetFlashCards?menuID=3": `[{"SideA":"chat","SideB":"cat"}]`,
	})

	cards, err := GetChapterCards(&MenuEntry{MenuID: 1, MenuTitle: "Chapter"})
	if err != nil {
		t.Fatal(err)
	}
	if len(cards) != 1 || cards[0].SideA != "chat" || cards[0].SideB != "cat" {
		t.Fatalf("got %v, want one chat/cat card", cards)
	}
	if requests["/api/GetSubMenus?parentID=2"] != 1 {
		t.Fatal("expected exactly one menu request for the subchapter")
	}
}

func TestDownloadFlashCardsForBookRemovesChapterEmphasis(t *testing.T) {
	dir := t.TempDir()
	previousDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(previousDir); err != nil {
			t.Error(err)
		}
	})

	stubLanguageLab(t, map[string]string{
		"/api/GetSubMenus?parentID=1": `[{"Menu_ID":2,"MenuTitle":"Flashcards"}]`,
		"/api/GetSubMenus?parentID=2": `[
			{"Menu_ID":3,"MenuTitle":"<em>1. Le <i>chat</i></em>","FlashCardsAndQuiz":true},
			{"Menu_ID":4,"MenuTitle":"<em>X</em>","FlashCardsAndQuiz":true}
		]`,
		"/api/GetSubMenus?parentID=3": `[{"Menu_ID":5,"MenuTitle":"Flashcards: Study Mode"}]`,
		"/api/GetSubMenus?parentID=4": `[{"Menu_ID":6,"MenuTitle":"Flashcards: Study Mode"}]`,
		"/api/GetFlashCards?menuID=5": `[{"SideA":"<i>chat</i>","SideB":"cat"}]`,
		"/api/GetFlashCards?menuID=6": `[{"SideA":"x","SideB":"y"}]`,
	})

	language := &MenuEntry{MenuTitle: "French"}
	book := &MenuEntry{MenuID: 1, MenuTitle: "Example"}
	if err := DownloadFlashCardsForBook(language, book); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile("output/Example.txt")
	if err != nil {
		t.Fatal(err)
	}
	want := FileStart +
		"<i>chat</i>\tcat\tExample 01. (F2E) Le chat\n" +
		"cat\t<i>chat</i>\tExample 01. (E2F) Le chat\n" +
		"x\ty\tExample X\n" +
		"y\tx\tExample X\n"
	if string(got) != want {
		t.Fatalf("export = %q\nwant     %q", got, want)
	}
}

func stubLanguageLab(t *testing.T, responses map[string]string) map[string]int {
	t.Helper()
	requests := make(map[string]int)
	previousClient := http.DefaultClient
	http.DefaultClient = &http.Client{Transport: testTransport(func(request *http.Request) (*http.Response, error) {
		path := request.URL.RequestURI()
		requests[path]++
		body, found := responses[path]
		if !found {
			return nil, fmt.Errorf("unexpected request to %s", path)
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}
	t.Cleanup(func() { http.DefaultClient = previousClient })
	return requests
}

type testTransport func(*http.Request) (*http.Response, error)

func (transport testTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	return transport(request)
}
