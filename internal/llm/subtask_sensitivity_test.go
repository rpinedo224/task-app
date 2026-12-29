package llm

import (
	"testing"
	"time"
)

func TestSubtaskSensitivityFiftyCases(t *testing.T) {
	now := time.Date(2026, 12, 28, 9, 0, 0, 0, time.Local)
	cases := []struct {
		name     string
		raw      string
		model    []ParsedTask
		nest     bool
		children int
		parent   string
	}{
		{
			name: "call grandpa to discuss two topics",
			raw:  "I want to call grandpa back at 4PM tomorrow to discuss storage and rent rates",
			model: []ParsedTask{{
				Title: "Call grandpa", Category: "Inbox", Priority: "normal", TimePhrase: "4PM tomorrow", SourceQuote: "call grandpa back at 4PM tomorrow",
			}},
			nest: true, children: 2, parent: "Call grandpa",
		},
		{
			name: "meeting about budget and timeline",
			raw:  "meet Sam tomorrow to discuss budget and timeline",
			model: []ParsedTask{{
				Title: "Meet Sam", Category: "Inbox", Priority: "normal", TimePhrase: "tomorrow", SourceQuote: "meet Sam tomorrow",
			}},
			nest: true, children: 2, parent: "Meet Sam",
		},
		{
			name: "email about invoice and contract",
			raw:  "email Jordan about the invoice and the contract",
			model: []ParsedTask{{
				Title: "Email Jordan", Category: "Inbox", Priority: "normal", SourceQuote: "email Jordan",
			}},
			nest: true, children: 2, parent: "Email Jordan",
		},
		{
			name: "call to cover launch risks and staffing",
			raw:  "call Priya to cover launch risks and staffing",
			model: []ParsedTask{{
				Title: "Call Priya", Category: "Inbox", Priority: "normal", SourceQuote: "call Priya",
			}},
			nest: true, children: 2, parent: "Call Priya",
		},
		{
			name: "review notes to review copy and numbers",
			raw:  "open the deck to review copy and numbers",
			model: []ParsedTask{{
				Title: "Open the deck", Category: "Inbox", Priority: "normal", SourceQuote: "open the deck",
			}},
			nest: true, children: 2, parent: "Open the deck",
		},
		{
			name: "pack trip colon list",
			raw:  "pack for the trip: passport, charger, meds",
			model: []ParsedTask{{
				Title: "Pack for the trip", Category: "Inbox", Priority: "normal", SourceQuote: "pack for the trip",
			}},
			nest: true, children: 3, parent: "Pack for the trip",
		},
		{
			name: "plan offsite colon list",
			raw:  "plan the offsite: venue, catering, invites",
			model: []ParsedTask{{
				Title: "Plan the offsite", Category: "Inbox", Priority: "normal", SourceQuote: "plan the offsite",
			}},
			nest: true, children: 3, parent: "Plan the offsite",
		},
		{
			name: "clean kitchen including list",
			raw:  "clean the kitchen including counters and the sink",
			model: []ParsedTask{{
				Title: "Clean the kitchen", Category: "Inbox", Priority: "normal", SourceQuote: "clean the kitchen",
			}},
			nest: true, children: 2, parent: "Clean the kitchen",
		},
		{
			name: "prep dinner including sides",
			raw:  "prep dinner including salad and dessert",
			model: []ParsedTask{{
				Title: "Prep dinner", Category: "Inbox", Priority: "normal", SourceQuote: "prep dinner",
			}},
			nest: true, children: 2, parent: "Prep dinner",
		},
		{
			name: "interview prep sentence parts",
			raw:  "get ready for the interview. print resume, pick outfit, charge laptop",
			model: []ParsedTask{{
				Title: "Get ready for the interview", Category: "Inbox", Priority: "normal", SourceQuote: "get ready for the interview",
			}},
			nest: true, children: 3, parent: "Get ready for the interview",
		},
		{
			name: "first then bike steps",
			raw:  "fix the bike. first check the tire pressure then oil the chain",
			model: []ParsedTask{{
				Title: "Fix the bike", Category: "Inbox", Priority: "normal", SourceQuote: "fix the bike",
				Subtasks: []ParsedTask{
					{Title: "Check tire pressure", Category: "Inbox", Priority: "normal", SourceQuote: "check the tire pressure"},
					{Title: "Oil the chain", Category: "Inbox", Priority: "normal", SourceQuote: "oil the chain"},
				},
			}},
			nest: true, children: 2, parent: "Fix the bike",
		},
		{
			name: "passport first then steps",
			raw:  "renew passport. first get photos then mail the form",
			model: []ParsedTask{{
				Title: "Renew passport", Category: "Inbox", Priority: "normal", SourceQuote: "renew passport",
				Subtasks: []ParsedTask{
					{Title: "Get photos", Category: "Inbox", Priority: "normal", SourceQuote: "get photos"},
					{Title: "Mail the form", Category: "Inbox", Priority: "normal", SourceQuote: "mail the form"},
				},
			}},
			nest: true, children: 2, parent: "Renew passport",
		},
		{
			name: "dated leak steps inherit parent day",
			raw:  "fix the leak tomorrow. first shut off the water then call a plumber",
			model: []ParsedTask{
				{Title: "Fix the leak", Category: "Inbox", Priority: "normal", TimePhrase: "tomorrow", SourceQuote: "fix the leak tomorrow"},
				{Title: "Shut off the water", Category: "Inbox", Priority: "normal", SourceQuote: "shut off the water"},
				{Title: "Call a plumber", Category: "Inbox", Priority: "normal", SourceQuote: "call a plumber"},
			},
			nest: true, children: 2, parent: "Fix the leak",
		},
		{
			name: "bullet packing list",
			raw:  "pack for the trip\n- passport\n- charger\n- meds",
			model: []ParsedTask{{
				Title: "Pack for the trip", Category: "Inbox", Priority: "normal", SourceQuote: "pack for the trip",
			}},
			nest: true, children: 3, parent: "Pack for the trip",
		},
		{
			name: "numbered launch steps",
			raw:  "launch the newsletter\n1. write the draft\n2. pick a subject\n3. send a test",
			model: []ParsedTask{{
				Title: "Launch the newsletter", Category: "Inbox", Priority: "normal", SourceQuote: "launch the newsletter",
			}},
			nest: true, children: 3, parent: "Launch the newsletter",
		},
		{
			name: "host dinner colon list",
			raw:  "host dinner: shop, cook, set the table",
			model: []ParsedTask{{
				Title: "Host dinner", Category: "Inbox", Priority: "normal", SourceQuote: "host dinner",
			}},
			nest: true, children: 3, parent: "Host dinner",
		},
		{
			name: "cook brunch including drinks",
			raw:  "cook brunch including eggs and coffee",
			model: []ParsedTask{{
				Title: "Cook brunch", Category: "Inbox", Priority: "normal", SourceQuote: "cook brunch",
			}},
			nest: true, children: 2, parent: "Cook brunch",
		},
		{
			name: "organize garage sentence parts",
			raw:  "organize the garage. sort tools, donate extras, sweep the floor",
			model: []ParsedTask{{
				Title: "Organize the garage", Category: "Inbox", Priority: "normal", SourceQuote: "organize the garage",
			}},
			nest: true, children: 3, parent: "Organize the garage",
		},
		{
			name: "write report colon list",
			raw:  "write the report: outline, draft, edit",
			model: []ParsedTask{{
				Title: "Write the report", Category: "Inbox", Priority: "normal", SourceQuote: "write the report",
			}},
			nest: true, children: 3, parent: "Write the report",
		},
		{
			name: "build shelf and list",
			raw:  "build the shelf: cut boards and sand edges",
			model: []ParsedTask{{
				Title: "Build the shelf", Category: "Inbox", Priority: "normal", SourceQuote: "build the shelf",
			}},
			nest: true, children: 2, parent: "Build the shelf",
		},
		{
			name: "book trip colon list",
			raw:  "book the trip: flights, hotel, rental car",
			model: []ParsedTask{{
				Title: "Book the trip", Category: "Inbox", Priority: "normal", SourceQuote: "book the trip",
			}},
			nest: true, children: 3, parent: "Book the trip",
		},
		{
			name: "buy groceries colon list",
			raw:  "buy groceries: milk, eggs, bread",
			model: []ParsedTask{{
				Title: "Buy groceries", Category: "Inbox", Priority: "normal", SourceQuote: "buy groceries",
			}},
			nest: true, children: 3, parent: "Buy groceries",
		},
		{
			name: "finish taxes sentence parts",
			raw:  "finish taxes. gather receipts, fill the form, mail the return",
			model: []ParsedTask{{
				Title: "Finish taxes", Category: "Inbox", Priority: "normal", SourceQuote: "finish taxes",
			}},
			nest: true, children: 3, parent: "Finish taxes",
		},
		{
			name: "start garden colon list",
			raw:  "start the garden: buy soil, plant seeds, water beds",
			model: []ParsedTask{{
				Title: "Start the garden", Category: "Inbox", Priority: "normal", SourceQuote: "start the garden",
			}},
			nest: true, children: 3, parent: "Start the garden",
		},
		{
			name: "handle move colon list",
			raw:  "handle the move: book movers, pack kitchen, change address",
			model: []ParsedTask{{
				Title: "Handle the move", Category: "Inbox", Priority: "normal", SourceQuote: "handle the move",
			}},
			nest: true, children: 3, parent: "Handle the move",
		},
		{
			name: "sort mail sentence parts",
			raw:  "sort the mail. pay bills, file statements, shred junk",
			model: []ParsedTask{{
				Title: "Sort the mail", Category: "Inbox", Priority: "normal", SourceQuote: "sort the mail",
			}},
			nest: true, children: 3, parent: "Sort the mail",
		},
		{
			name: "wash car including wheels",
			raw:  "wash the car including wheels and windows",
			model: []ParsedTask{{
				Title: "Wash the car", Category: "Inbox", Priority: "normal", SourceQuote: "wash the car",
			}},
			nest: true, children: 2, parent: "Wash the car",
		},
		{
			name: "model siblings nest under packing parent",
			raw:  "pack for the trip: passport, charger, meds",
			model: []ParsedTask{
				{Title: "Pack for the trip", Category: "Inbox", Priority: "normal", SourceQuote: "pack for the trip"},
				{Title: "Pack passport", Category: "Inbox", Priority: "normal", SourceQuote: "passport"},
				{Title: "Pack charger", Category: "Inbox", Priority: "normal", SourceQuote: "charger"},
				{Title: "Pack meds", Category: "Inbox", Priority: "normal", SourceQuote: "meds"},
			},
			nest: true, children: 3, parent: "Pack for the trip",
		},
		{
			name: "model siblings nest under grandpa call",
			raw:  "I want to call grandpa back at 4PM tomorrow to discuss storage and rent rates",
			model: []ParsedTask{
				{Title: "Call grandpa", Category: "Inbox", Priority: "normal", TimePhrase: "4PM tomorrow", SourceQuote: "call grandpa back at 4PM tomorrow"},
				{Title: "Discuss storage", Category: "Inbox", Priority: "normal", SourceQuote: "storage"},
				{Title: "Discuss rent rates", Category: "Inbox", Priority: "normal", SourceQuote: "rent rates"},
			},
			nest: true, children: 2, parent: "Call grandpa",
		},
		{
			name: "missing parent restored for first then",
			raw:  "renew passport. first get photos then mail the form",
			model: []ParsedTask{{
				Title: "Get photos", Category: "Inbox", Priority: "normal", SourceQuote: "renew passport",
				Subtasks: []ParsedTask{
					{Title: "Mail the form", Category: "Inbox", Priority: "normal", SourceQuote: "mail the form"},
				},
			}},
			nest: true, children: 2, parent: "Renew passport",
		},
		{
			name: "then steps without first still nest",
			raw:  "fix the bike. check the tire pressure then oil the chain",
			model: []ParsedTask{{
				Title: "Fix the bike", Category: "Inbox", Priority: "normal", SourceQuote: "fix the bike",
			}},
			nest: true, children: 2, parent: "Fix the bike",
		},
		{
			name: "need to pack colon list",
			raw:  "need to pack for the trip: passport, charger",
			model: []ParsedTask{{
				Title: "Pack for the trip", Category: "Inbox", Priority: "normal", SourceQuote: "pack for the trip",
			}},
			nest: true, children: 2, parent: "Pack for the trip",
		},
		{
			name: "please clean including list",
			raw:  "please clean the kitchen including counters and the sink",
			model: []ParsedTask{{
				Title: "Clean the kitchen", Category: "Inbox", Priority: "normal", SourceQuote: "clean the kitchen",
			}},
			nest: true, children: 2, parent: "Clean the kitchen",
		},
		{
			name: "talk about two topics",
			raw:  "call mom to talk about the visit and the gift",
			model: []ParsedTask{{
				Title: "Call mom", Category: "Inbox", Priority: "normal", SourceQuote: "call mom",
			}},
			nest: true, children: 2, parent: "Call mom",
		},
		{
			name: "ship order colon list",
			raw:  "ship the order: print label, pack box, drop off",
			model: []ParsedTask{{
				Title: "Ship the order", Category: "Inbox", Priority: "normal", SourceQuote: "ship the order",
			}},
			nest: true, children: 3, parent: "Ship the order",
		},
		{
			name: "make slides colon list",
			raw:  "make the slides: outline, draft, rehearse",
			model: []ParsedTask{{
				Title: "Make the slides", Category: "Inbox", Priority: "normal", SourceQuote: "make the slides",
			}},
			nest: true, children: 3, parent: "Make the slides",
		},
		{
			name: "do taxes including receipts",
			raw:  "do taxes including receipts and forms",
			model: []ParsedTask{{
				Title: "Do taxes", Category: "Inbox", Priority: "normal", SourceQuote: "do taxes",
			}},
			nest: true, children: 2, parent: "Do taxes",
		},
		{
			name: "file claim sentence parts",
			raw:  "file the claim. photograph damage, call insurer, upload forms",
			model: []ParsedTask{{
				Title: "File the claim", Category: "Inbox", Priority: "normal", SourceQuote: "file the claim",
			}},
			nest: true, children: 3, parent: "File the claim",
		},
		{
			name: "pay bills colon list",
			raw:  "pay bills: rent, electric, internet",
			model: []ParsedTask{{
				Title: "Pay bills", Category: "Inbox", Priority: "normal", SourceQuote: "pay bills",
			}},
			nest: true, children: 3, parent: "Pay bills",
		},
		{
			name: "order supplies colon list",
			raw:  "order supplies: paper, toner, folders",
			model: []ParsedTask{{
				Title: "Order supplies", Category: "Inbox", Priority: "normal", SourceQuote: "order supplies",
			}},
			nest: true, children: 3, parent: "Order supplies",
		},
		{
			name: "fold laundry including towels",
			raw:  "fold laundry including towels and sheets",
			model: []ParsedTask{{
				Title: "Fold laundry", Category: "Inbox", Priority: "normal", SourceQuote: "fold laundry",
			}},
			nest: true, children: 2, parent: "Fold laundry",
		},
		{
			name: "independent milk and pharmacy stay siblings",
			raw:  "buy milk tomorrow and call the pharmacy",
			model: []ParsedTask{{
				Title: "Buy milk", Category: "Inbox", Priority: "normal", TimePhrase: "tomorrow", SourceQuote: "buy milk tomorrow",
				Subtasks: []ParsedTask{{
					Title: "Call the pharmacy", Category: "Inbox", Priority: "normal", SourceQuote: "call the pharmacy",
				}},
			}},
			nest: false,
		},
		{
			name: "two chores joined by and stay siblings",
			raw:  "unload the dishwasher and wipe the counters",
			model: []ParsedTask{
				{Title: "Unload the dishwasher", Category: "Inbox", Priority: "normal", SourceQuote: "unload the dishwasher"},
				{Title: "Wipe the counters", Category: "Inbox", Priority: "normal", SourceQuote: "wipe the counters"},
			},
			nest: false,
		},
		{
			name: "leading date list stays siblings",
			raw:  "tomorrow: gym in the morning, groceries after work",
			model: []ParsedTask{
				{Title: "Go to the gym", Category: "Inbox", Priority: "normal", TimePhrase: "tomorrow", SourceQuote: "gym in the morning"},
				{Title: "Buy groceries", Category: "Inbox", Priority: "normal", TimePhrase: "tomorrow", SourceQuote: "groceries after work"},
			},
			nest: false,
		},
		{
			name: "multiline independent todos stay siblings",
			raw:  "finish slides tonight\nemail them to Jordan\nprint 3 copies tomorrow",
			model: []ParsedTask{
				{Title: "Finish slides", Category: "Inbox", Priority: "normal", TimePhrase: "tonight", SourceQuote: "finish slides tonight"},
				{Title: "Email them to Jordan", Category: "Inbox", Priority: "normal", SourceQuote: "email them to Jordan"},
				{Title: "Print 3 copies", Category: "Inbox", Priority: "normal", TimePhrase: "tomorrow", SourceQuote: "print 3 copies tomorrow"},
			},
			nest: false,
		},
		{
			name: "cake pickup and dropoff stay siblings",
			raw:  "pick up cake Saturday and drop it off Sunday",
			model: []ParsedTask{
				{Title: "Pick up cake", Category: "Inbox", Priority: "normal", TimePhrase: "Saturday", SourceQuote: "pick up cake Saturday"},
				{Title: "Drop off cake", Category: "Inbox", Priority: "normal", TimePhrase: "Sunday", SourceQuote: "drop it off Sunday"},
			},
			nest: false,
		},
		{
			name: "plants and cat stay siblings",
			raw:  "in 2 days water the plants and feed the cat",
			model: []ParsedTask{
				{Title: "Water the plants", Category: "Inbox", Priority: "normal", TimePhrase: "in 2 days", SourceQuote: "water the plants"},
				{Title: "Feed the cat", Category: "Inbox", Priority: "normal", TimePhrase: "in 2 days", SourceQuote: "feed the cat"},
			},
			nest: false,
		},
		{
			name: "invoice and books stay siblings",
			raw:  "January 4: send invoices and update the books",
			model: []ParsedTask{
				{Title: "Send invoices", Category: "Inbox", Priority: "normal", TimePhrase: "January 4", SourceQuote: "send invoices"},
				{Title: "Update the books", Category: "Inbox", Priority: "normal", TimePhrase: "January 4", SourceQuote: "update the books"},
			},
			nest: false,
		},
		{
			name: "single call with one topic can nest that topic",
			raw:  "call grandpa tomorrow to discuss storage",
			model: []ParsedTask{{
				Title: "Call grandpa", Category: "Inbox", Priority: "normal", TimePhrase: "tomorrow", SourceQuote: "call grandpa tomorrow to discuss storage",
				Subtasks: []ParsedTask{{
					Title: "Discuss storage", Category: "Inbox", Priority: "normal", SourceQuote: "discuss storage",
				}},
			}},
			nest: true, children: 1, parent: "Call grandpa",
		},
		{
			name: "venting plus one action stays one task",
			raw:  "the kitchen is a mess. unload the dishwasher",
			model: []ParsedTask{{
				Title: "Unload the dishwasher", Category: "Inbox", Priority: "normal", SourceQuote: "unload the dishwasher",
			}},
			nest: false,
		},
	}

	if len(cases) != 50 {
		t.Fatalf("cases = %d, want 50", len(cases))
	}

	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			tasks := Normalize(item.raw, item.model)
			if err := ResolveTasks(tasks, now); err != nil {
				t.Fatal(err)
			}
			if err := Verify(item.raw, tasks); err != nil {
				t.Fatal(err)
			}
			if item.nest {
				if len(tasks) != 1 || len(tasks[0].Subtasks) != item.children {
					t.Fatalf("got %#v", tasks)
				}
				if item.parent != "" && tasks[0].Title != item.parent {
					t.Fatalf("parent = %q want %q", tasks[0].Title, item.parent)
				}
				for _, child := range tasks[0].Subtasks {
					if child.Title == "" || child.SourceQuote == "" {
						t.Fatalf("empty child %#v", child)
					}
				}
				return
			}
			for _, task := range tasks {
				if len(task.Subtasks) != 0 {
					t.Fatalf("unexpected subtasks %#v", tasks)
				}
			}
		})
	}
}
