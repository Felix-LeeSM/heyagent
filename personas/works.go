package personas

type Work struct {
	ID       string
	Title    string
	Category string
}

func WorkCatalog() map[string]Work {
	items := []Work{
		{ID: "perfect_days", Title: "Perfect Days", Category: "film"},
		{ID: "after_life", Title: "After Life (1998)", Category: "film"},
		{ID: "paterson", Title: "Paterson", Category: "film"},
		{ID: "little_forest", Title: "Little Forest (2014)", Category: "film"},
		{ID: "tokyo_story", Title: "Tokyo Story", Category: "film"},
		{ID: "the_lunchbox", Title: "The Lunchbox", Category: "film"},
		{ID: "before_sunrise", Title: "Before Sunrise", Category: "film"},
		{ID: "whisper_of_the_heart", Title: "Whisper of the Heart", Category: "film"},
		{ID: "earthsea", Title: "A Wizard of Earthsea", Category: "book"},
		{ID: "persuasion", Title: "Persuasion", Category: "book"},
		{ID: "kitchen", Title: "Kitchen (Banana Yoshimoto)", Category: "book"},
		{ID: "the_hobbit", Title: "The Hobbit", Category: "book"},
		{ID: "tale_of_genji", Title: "The Tale of Genji", Category: "book"},
		{ID: "anne", Title: "Anne of Green Gables", Category: "book"},
		{ID: "the_little_prince", Title: "The Little Prince", Category: "book"},
		{ID: "for_lovers", Title: "Lamp · For Lovers", Category: "music"},
		{ID: "waltz_for_debby", Title: "Bill Evans Trio · Waltz for Debby", Category: "music"},
		{ID: "kind_of_blue", Title: "Miles Davis · Kind of Blue", Category: "music"},
		{ID: "in_rainbows", Title: "Radiohead · In Rainbows", Category: "music"},
		{ID: "local_film_retrospective", Title: "독립영화 회고전", Category: "event"},
		{ID: "winter_craft_market", Title: "겨울 수공예 장터", Category: "event"},
		{ID: "neighborhood_photo_exhibit", Title: "동네 흑백 사진전", Category: "event"},
		{ID: "botanical_night_walk", Title: "식물원 야간 산책", Category: "event"},
	}
	out := make(map[string]Work, len(items))
	for _, w := range items {
		out[w.ID] = w
	}
	return out
}

func Works() map[string]string {
	catalog := WorkCatalog()
	out := make(map[string]string, len(catalog))
	for id, w := range catalog {
		out[id] = w.Title + " · " + w.Category
	}
	return out
}
