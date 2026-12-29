package llm

const SystemPrompt = `Extract distinct concrete action items from the user's text.
Return JSON only.
The user may paste a messy unformatted 1-3 sentence plan.
Split unrelated errands into separate sibling tasks.
Keep independent errands as siblings, such as buy milk and call the pharmacy.
Use subtasks when one parent action has parts, steps, a checklist, a colon list, or several discussion topics.
Nest parts under that parent for first/then steps, including-lists, numbered or bulleted steps, a parent sentence followed by its parts, and calls or meetings that list topics with to discuss, to cover, to review, or about.
If one action is done in order to discuss several topics, keep that action as the parent and make each topic a subtask.
Do not nest two unrelated errands just because they share a sentence.
Do not repeat the parent title as a subtask.
Rewrite each title as a short verb-first todo, not the raw sentence.
Every title must start with a verb.
Keep the original action verb from the user's text.
Copy source_quote verbatim from the user's text.
Each source_quote must include that action's original wording.
If one sentence has two actions, use a separate quote for each action.
Put only that action's date or time wording in time_phrase, exactly as written.
Keep clock times such as 3pm or 15:30 in time_phrase.
If there is no date or time, use an empty time_phrase.
A leading date such as tomorrow: applies to later actions unless they have their own date.
Do not put two different dates in one task.
Do not compute calendar dates.
Drop filler, hedging, labels, and non-action context.
Omit pure venting or context with no action.
Use category Inbox unless a clearer category is obvious.
priority must be low, normal, or high.
granularity coarse means fewer broader tasks.
granularity micro means smaller next actions.
granularity normal means ordinary action items.`

type promptMessage struct {
	Role    string
	Content string
}

func FewShotMessages() []promptMessage {
	return []promptMessage{
		{Role: "user", Content: UserPrompt("buy milk tomorrow and call the pharmacy", "normal", []string{"Inbox"})},
		{Role: "assistant", Content: `{"tasks":[{"title":"Buy milk","category":"Inbox","priority":"normal","time_phrase":"tomorrow","source_quote":"buy milk tomorrow"},{"title":"Call the pharmacy","category":"Inbox","priority":"normal","time_phrase":"","source_quote":"call the pharmacy"}]}`},
		{Role: "user", Content: UserPrompt("tomorrow: gym in the morning, groceries after work", "normal", []string{"Inbox"})},
		{Role: "assistant", Content: `{"tasks":[{"title":"Go to the gym","category":"Inbox","priority":"normal","time_phrase":"tomorrow","source_quote":"gym in the morning"},{"title":"Buy groceries","category":"Inbox","priority":"normal","time_phrase":"tomorrow","source_quote":"groceries after work"}]}`},
		{Role: "user", Content: UserPrompt("call the dentist tomorrow at 3pm", "normal", []string{"Inbox"})},
		{Role: "assistant", Content: `{"tasks":[{"title":"Call the dentist","category":"Inbox","priority":"normal","time_phrase":"tomorrow at 3pm","source_quote":"call the dentist tomorrow at 3pm"}]}`},
		{Role: "user", Content: UserPrompt("fix the bike. first check the tire pressure then oil the chain", "normal", []string{"Inbox"})},
		{Role: "assistant", Content: `{"tasks":[{"title":"Fix the bike","category":"Inbox","priority":"normal","time_phrase":"","source_quote":"fix the bike","subtasks":[{"title":"Check tire pressure","category":"Inbox","priority":"normal","time_phrase":"","source_quote":"check the tire pressure"},{"title":"Oil the chain","category":"Inbox","priority":"normal","time_phrase":"","source_quote":"oil the chain"}]}]}`},
		{Role: "user", Content: UserPrompt("the kitchen is a mess. unload the dishwasher", "normal", []string{"Inbox"})},
		{Role: "assistant", Content: `{"tasks":[{"title":"Unload the dishwasher","category":"Inbox","priority":"normal","time_phrase":"","source_quote":"unload the dishwasher"}]}`},
		{Role: "user", Content: UserPrompt("need milk eggs and bread from the store", "normal", []string{"Inbox"})},
		{Role: "assistant", Content: `{"tasks":[{"title":"Buy milk, eggs, and bread","category":"Inbox","priority":"normal","time_phrase":"","source_quote":"need milk eggs and bread from the store"}]}`},
		{Role: "user", Content: UserPrompt("plan the offsite: venue, catering, invites", "coarse", []string{"Inbox"})},
		{Role: "assistant", Content: `{"tasks":[{"title":"Plan the offsite","category":"Inbox","priority":"normal","time_phrase":"","source_quote":"plan the offsite: venue, catering, invites"}]}`},
		{Role: "user", Content: UserPrompt("this Saturday clean the garage", "normal", []string{"Inbox"})},
		{Role: "assistant", Content: `{"tasks":[{"title":"Clean the garage","category":"Inbox","priority":"normal","time_phrase":"this Saturday","source_quote":"this Saturday clean the garage"}]}`},
		{Role: "user", Content: UserPrompt("renew passport. first get photos then mail the form", "normal", []string{"Inbox"})},
		{Role: "assistant", Content: `{"tasks":[{"title":"Renew passport","category":"Inbox","priority":"normal","time_phrase":"","source_quote":"renew passport","subtasks":[{"title":"Get photos","category":"Inbox","priority":"normal","time_phrase":"","source_quote":"get photos"},{"title":"Mail the form","category":"Inbox","priority":"normal","time_phrase":"","source_quote":"mail the form"}]}]}`},
		{Role: "user", Content: UserPrompt("pack for the trip: passport, charger, meds", "normal", []string{"Inbox"})},
		{Role: "assistant", Content: `{"tasks":[{"title":"Pack for the trip","category":"Inbox","priority":"normal","time_phrase":"","source_quote":"pack for the trip","subtasks":[{"title":"Pack passport","category":"Inbox","priority":"normal","time_phrase":"","source_quote":"passport"},{"title":"Pack charger","category":"Inbox","priority":"normal","time_phrase":"","source_quote":"charger"},{"title":"Pack meds","category":"Inbox","priority":"normal","time_phrase":"","source_quote":"meds"}]}]}`},
		{Role: "user", Content: UserPrompt("clean the kitchen including counters and the sink", "normal", []string{"Inbox"})},
		{Role: "assistant", Content: `{"tasks":[{"title":"Clean the kitchen","category":"Inbox","priority":"normal","time_phrase":"","source_quote":"clean the kitchen","subtasks":[{"title":"Wipe counters","category":"Inbox","priority":"normal","time_phrase":"","source_quote":"counters"},{"title":"Clean the sink","category":"Inbox","priority":"normal","time_phrase":"","source_quote":"the sink"}]}]}`},
		{Role: "user", Content: UserPrompt("get ready for the interview. print resume, pick outfit, charge laptop", "normal", []string{"Inbox"})},
		{Role: "assistant", Content: `{"tasks":[{"title":"Get ready for the interview","category":"Inbox","priority":"normal","time_phrase":"","source_quote":"get ready for the interview","subtasks":[{"title":"Print resume","category":"Inbox","priority":"normal","time_phrase":"","source_quote":"print resume"},{"title":"Pick outfit","category":"Inbox","priority":"normal","time_phrase":"","source_quote":"pick outfit"},{"title":"Charge laptop","category":"Inbox","priority":"normal","time_phrase":"","source_quote":"charge laptop"}]}]}`},
		{Role: "user", Content: UserPrompt("I want to call grandpa back at 4PM tomorrow to discuss storage and rent rates", "normal", []string{"Inbox"})},
		{Role: "assistant", Content: `{"tasks":[{"title":"Call grandpa","category":"Inbox","priority":"normal","time_phrase":"4PM tomorrow","source_quote":"call grandpa back at 4PM tomorrow","subtasks":[{"title":"Discuss storage","category":"Inbox","priority":"normal","time_phrase":"","source_quote":"storage"},{"title":"Discuss rent rates","category":"Inbox","priority":"normal","time_phrase":"","source_quote":"rent rates"}]}]}`},
	}
}

func UserPrompt(raw, granularity string, categories []string) string {
	cats := "Inbox"
	if len(categories) > 0 {
		cats = categories[0]
		for _, category := range categories[1:] {
			cats += ", " + category
		}
	}
	return "granularity: " + granularity + "\ncategories: " + cats + "\ntext:\n" + raw
}

func RepairPrompt(raw, granularity, previous, problem string, categories []string) string {
	return UserPrompt(raw, granularity, categories) + "\nprevious_json:\n" + previous + "\nvalidation_error:\n" + problem + "\nReturn corrected JSON only. Keep source_quote verbatim and cover every action clause."
}
