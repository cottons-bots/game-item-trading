package datamanagement

import (
	"encoding/json/v2"
	"fmt"
	"os"
)

var (
	idMap map[int]Item
	items ItemCatalog
)

type Item struct {
	ItemID       int      `json:"item_id"`
	ItemName     string   `json:"item_name"`
	ItemCategory []string `json:"item_category"`
	BotEmojiID   string   `json:"bot_emoji_id"`
}

type ItemCatalog struct {
	Items []Item `json:"items"`
}

func ParseIndexJson() ItemCatalog {
	dat, err := os.ReadFile("./items.json")
	if err != nil {
		fmt.Println(err)
	}

	err = json.Unmarshal(dat, &items)
	if err != nil {
		fmt.Println(err)
	}

	return items
}

func LookupByID(id int) (Item, bool) {
	item, ok := idMap[id]
	if !ok {
		return Item{0, "An item with that ID doesn't exist", nil, ""}, false
	}
	return item, true
}

func CreateMapFromStruct() map[int]Item {
	var item Item

	idMap = make(map[int]Item, len(items.Items))
	for _, item = range items.Items {
		idMap[item.ItemID] = item
	}

	fmt.Println("Map of items created")

	return idMap
}