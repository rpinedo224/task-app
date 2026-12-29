package llm

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLiveSubtaskSensitivityFiftyCases(t *testing.T) {
	if os.Getenv("TASK_APP_LIVE_LLM") != "1" {
		t.Skip("set TASK_APP_LIVE_LLM=1 to run live model cases")
	}
	keyPath := filepath.Join(os.Getenv("HOME"), "Library/Application Support/task-app/runtime/session.key")
	keyBytes, err := os.ReadFile(keyPath)
	if err != nil {
		t.Fatal(err)
	}
	client := NewClient("http://127.0.0.1:8080", "gemma-4-E2B-it-qat")
	client.APIKey = strings.TrimSpace(string(keyBytes))
	engine := NewEngine(client)
	engine.Now = func() time.Time { return time.Date(2026, 12, 28, 9, 0, 0, 0, time.Local) }

	cases := liveSubtaskCases()
	if len(cases) != 50 {
		t.Fatalf("live cases = %d, want 50", len(cases))
	}
	failed := 0
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
			defer cancel()
			got, err := engine.ParseCapture(ctx, ParseRequest{
				Raw:               item.raw,
				Granularity:       "normal",
				AllowedCategories: []string{"Inbox"},
			})
			if err != nil {
				failed++
				t.Fatalf("parse: %v json=%s", err, got.RawJSON)
			}
			if item.nest {
				minChildren := 2
				if item.name == "one topic call nests the topic" {
					minChildren = 1
				}
				if len(got.Tasks) != 1 || len(got.Tasks[0].Subtasks) < minChildren {
					failed++
					t.Fatalf("expected nested subtasks, got %#v", got.Tasks)
				}
				return
			}
			for _, task := range got.Tasks {
				if len(task.Subtasks) != 0 {
					failed++
					t.Fatalf("unexpected subtasks %#v", got.Tasks)
				}
			}
		})
	}
}

type liveCase struct {
	name string
	raw  string
	nest bool
}

func liveSubtaskCases() []liveCase {
	return []liveCase{
		{"grandpa discuss storage and rent", "I want to call grandpa back at 4PM tomorrow to discuss storage and rent rates", true},
		{"meet Sam budget and timeline", "meet Sam tomorrow to discuss budget and timeline", true},
		{"email invoice and contract", "email Jordan about the invoice and the contract", true},
		{"call Priya launch risks and staffing", "call Priya to cover launch risks and staffing", true},
		{"review copy and numbers", "open the deck to review copy and numbers", true},
		{"pack trip colon", "pack for the trip: passport, charger, meds", true},
		{"plan offsite colon", "plan the offsite: venue, catering, invites", true},
		{"clean kitchen including", "clean the kitchen including counters and the sink", true},
		{"prep dinner including", "prep dinner including salad and dessert", true},
		{"interview prep parts", "get ready for the interview. print resume, pick outfit, charge laptop", true},
		{"bike first then", "fix the bike. first check the tire pressure then oil the chain", true},
		{"passport first then", "renew passport. first get photos then mail the form", true},
		{"leak tomorrow steps", "fix the leak tomorrow. first shut off the water then call a plumber", true},
		{"pack bullets", "pack for the trip\n- passport\n- charger\n- meds", true},
		{"newsletter numbered", "launch the newsletter\n1. write the draft\n2. pick a subject\n3. send a test", true},
		{"host dinner colon", "host dinner: shop, cook, set the table", true},
		{"cook brunch including", "cook brunch including eggs and coffee", true},
		{"organize garage parts", "organize the garage. sort tools, donate extras, sweep the floor", true},
		{"write report colon", "write the report: outline, draft, edit", true},
		{"build shelf and", "build the shelf: cut boards and sand edges", true},
		{"book trip colon", "book the trip: flights, hotel, rental car", true},
		{"buy groceries colon", "buy groceries: milk, eggs, bread", true},
		{"finish taxes parts", "finish taxes. gather receipts, fill the form, mail the return", true},
		{"start garden colon", "start the garden: buy soil, plant seeds, water beds", true},
		{"handle move colon", "handle the move: book movers, pack kitchen, change address", true},
		{"sort mail parts", "sort the mail. pay bills, file statements, shred junk", true},
		{"wash car including", "wash the car including wheels and windows", true},
		{"bike then without first", "fix the bike. check the tire pressure then oil the chain", true},
		{"need to pack colon", "need to pack for the trip: passport, charger", true},
		{"please clean including", "please clean the kitchen including counters and the sink", true},
		{"call mom visit and gift", "call mom to talk about the visit and the gift", true},
		{"ship order colon", "ship the order: print label, pack box, drop off", true},
		{"make slides colon", "make the slides: outline, draft, rehearse", true},
		{"do taxes including", "do taxes including receipts and forms", true},
		{"file claim parts", "file the claim. photograph damage, call insurer, upload forms", true},
		{"pay bills colon", "pay bills: rent, electric, internet", true},
		{"order supplies colon", "order supplies: paper, toner, folders", true},
		{"fold laundry including", "fold laundry including towels and sheets", true},
		{"check systems colon", "check systems: backups, alerts, disks", true},
		{"clean bathroom colon", "clean the bathroom: sink, tub, mirror", true},
		{"milk and pharmacy siblings", "buy milk tomorrow and call the pharmacy", false},
		{"dishwasher and counters siblings", "unload the dishwasher and wipe the counters", false},
		{"tomorrow gym and groceries siblings", "tomorrow: gym in the morning, groceries after work", false},
		{"multiline todos siblings", "finish slides tonight\nemail them to Jordan\nprint 3 copies tomorrow", false},
		{"cake Saturday Sunday siblings", "pick up cake Saturday and drop it off Sunday", false},
		{"plants and cat siblings", "in 2 days water the plants and feed the cat", false},
		{"invoices and books siblings", "January 4: send invoices and update the books", false},
		{"one topic call nests the topic", "call grandpa tomorrow to discuss storage", true},
		{"one action after venting", "the kitchen is a mess. unload the dishwasher", false},
		{"grocery items stay one task", "need milk eggs and bread from the store", false},
	}
}
