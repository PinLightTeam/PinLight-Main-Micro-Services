package handlers

import (
	"encoding/json"
	"testing"

	usercases "github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/app/use_cases/user"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/domain/category"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/domain/post"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/domain/user"
)

func TestMappedEmptyListsRemainArrays(t *testing.T) {
	for name, value := range map[string]any{
		"users":           mapListItems(nil),
		"detail sessions": mapDetail(usercases.DetailResult{}).Sessions,
		"card sessions":   mapCard(user.Card{}).Sessions,
		"categories":      mapCategories(nil),
		"marks":           mapMarks(nil),
		"attractions":     mapAttractions(nil),
		"comments":        mapComments(nil),
		"posts":           mapPosts(nil),
		"buttons":         mapButtons(nil),
		"attachments":     mapPost(post.Post{}).Attachments,
		"moderation":      mapModerationCases(nil),
	} {
		t.Run(name, func(t *testing.T) {
			data, err := json.Marshal(value)
			if err != nil || string(data) != "[]" {
				t.Fatalf("got %s, %v; want []", data, err)
			}
		})
	}
	if mapPhotos(nil) != nil {
		t.Fatal("empty photos must retain their existing nil representation")
	}
}

func TestMappedListsPreserveOrderAndContent(t *testing.T) {
	categories := mapCategories([]category.Category{{ID: 2, CategoryName: "second"}, {ID: 1, CategoryName: "first"}})
	if len(categories) != 2 || categories[0].ID != 2 || categories[0].CategoryName != "second" || categories[1].ID != 1 {
		t.Fatalf("categories changed: %+v", categories)
	}
	buttons := mapButtons([][]post.Button{nil, {{Text: "second", URL: "https://example.com/2"}, {Text: "first", URL: "https://example.com/1"}}})
	if len(buttons) != 2 || buttons[0] == nil || len(buttons[1]) != 2 || buttons[1][0].Text != "second" || buttons[1][1].URL != "https://example.com/1" {
		t.Fatalf("buttons changed: %+v", buttons)
	}
}
