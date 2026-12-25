package handlers

import (
	"testing"

	"github.com/RealTimeMap/RealTimeMap-backend/services/mark-service/internal/app/use_cases/attraction"
)

func TestToAttractionResponseMapsSlidesAndBlocks(t *testing.T) {
	result := ToAttractionResponse(attraction.AttractionResult{
		Slides: []attraction.SlideResult{
			{Position: 2, Blocks: []attraction.SlideBlockResult{{Position: 3, Content: map[string]any{"text": "first"}}, {Position: 1, Content: map[string]any{"text": "second"}}}},
			{Position: 1},
		},
	})
	if len(result.Slides) != 2 || result.Slides[0].Position != 2 || result.Slides[1].Position != 1 {
		t.Fatalf("slide order changed: %+v", result.Slides)
	}
	blocks := result.Slides[0].Blocks
	if len(blocks) != 2 || blocks[0].Position != 3 || blocks[0].Content["text"] != "first" || blocks[1].Position != 1 || blocks[1].Content["text"] != "second" {
		t.Fatalf("blocks changed: %+v", blocks)
	}
	if result.Slides[1].Blocks == nil {
		t.Fatal("missing blocks must serialize as [], not null")
	}
	if empty := ToAttractionResponse(attraction.AttractionResult{}); empty.Slides == nil {
		t.Fatal("missing slides must serialize as [], not null")
	}
}
