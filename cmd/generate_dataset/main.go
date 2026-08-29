package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/jaiswalshivang/split-refund/backend/internal/models"
	"github.com/jaiswalshivang/split-refund/backend/internal/reasoning"
)

type SeedCaseDef struct {
	Archetype      string
	CustomerName   string
	CustomerID     string
	RestaurantName string
	RestaurantID   string
	RiderName      string
	RiderID        string
	Items          []models.OrderItem
	TotalAmount    float64
	SplitRest      float64
	SplitDP        float64
	SplitPlat      float64
	ComplaintText  string
	Category       string
	Action         string
	PrevComplaints int
	PrepTime       int
	ExpectedPrep   int
	TransitTime    int
	ExpectedTrans  int
	DelayFlag      string
	TelemetryNotes string
	DeliveryStatus string
}

func main() {
	cases := buildAllCases()

	var orders []models.Order
	var complaints []models.Complaint
	var deliveryEvents []models.DeliveryEvent
	var assembledCases []models.AssembledCase

	baseTime := time.Date(2026, 8, 20, 19, 0, 0, 0, time.UTC)

	for i, c := range cases {
		orderID := fmt.Sprintf("ord_%04d", 1001+i)
		complaintID := fmt.Sprintf("cmp_%04d", 5001+i)

		orderTime := baseTime.Add(time.Duration(i*17) * time.Minute)
		promisedBy := orderTime.Add(35 * time.Minute)
		pickupTime := orderTime.Add(time.Duration(c.PrepTime) * time.Minute)
		deliveredAt := pickupTime.Add(time.Duration(c.TransitTime) * time.Minute)
		filedAt := deliveredAt.Add(6 * time.Minute)

		order := models.Order{
			OrderID:             orderID,
			CustomerID:          c.CustomerID,
			CustomerName:        c.CustomerName,
			RestaurantID:        c.RestaurantID,
			RestaurantName:      c.RestaurantName,
			DeliveryPartnerID:   c.RiderID,
			DeliveryPartnerName: c.RiderName,
			Items:               c.Items,
			TotalAmount:         c.TotalAmount,
			Split: []models.SplitParty{
				{Party: "restaurant", PartyID: c.RestaurantID, Amount: c.SplitRest, Percentage: (c.SplitRest / c.TotalAmount) * 100},
				{Party: "delivery_partner", PartyID: c.RiderID, Amount: c.SplitDP, Percentage: (c.SplitDP / c.TotalAmount) * 100},
				{Party: "platform", PartyID: "swiggy_platform", Amount: c.SplitPlat, Percentage: (c.SplitPlat / c.TotalAmount) * 100},
			},
			OrderTime:      orderTime.Format(time.RFC3339),
			PromisedBy:     promisedBy.Format(time.RFC3339),
			DeliveredAt:    deliveredAt.Format(time.RFC3339),
			DeliveryStatus: c.DeliveryStatus,
		}

		complaint := models.Complaint{
			ComplaintID:                 complaintID,
			OrderID:                     orderID,
			CustomerID:                  c.CustomerID,
			CustomerText:                c.ComplaintText,
			DisputeCategory:             c.Category,
			RequestedAction:             c.Action,
			FiledAt:                     filedAt.Format(time.RFC3339),
			CustomerDisputeHistoryCount: c.PrevComplaints,
		}

		deliveryEvent := models.DeliveryEvent{
			OrderID:                    orderID,
			AssignedAt:                 orderTime.Add(1 * time.Minute).Format(time.RFC3339),
			RiderArrivalAtRestaurant:   orderTime.Add(10 * time.Minute).Format(time.RFC3339),
			PickupTime:                 pickupTime.Format(time.RFC3339),
			ActualDeliveryTime:         deliveredAt.Format(time.RFC3339),
			KitchenPrepTimeMinutes:     c.PrepTime,
			ExpectedPrepTimeMinutes:    c.ExpectedPrep,
			TransitTimeMinutes:         c.TransitTime,
			ExpectedTransitTimeMinutes: c.ExpectedTrans,
			DelaySourceFlag:            c.DelayFlag,
			TelemetryNotes:             c.TelemetryNotes,
		}

		orders = append(orders, order)
		complaints = append(complaints, complaint)
		deliveryEvents = append(deliveryEvents, deliveryEvent)
		assembledCases = append(assembledCases, models.AssembledCase{
			Archetype:     c.Archetype,
			Order:         order,
			Complaint:     complaint,
			DeliveryEvent: deliveryEvent,
		})
	}

	dataDir := "data"
	frontendDataDir := filepath.Join("..", "frontend", "app", "data")
	if _, err := os.Stat("backend"); err == nil {
		dataDir = filepath.Join("backend", "data")
		frontendDataDir = filepath.Join("frontend", "app", "data")
	}
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		fmt.Printf("Failed to create dir: %v\n", err)
		return
	}

	engine := reasoning.NewEngine()
	ctx := context.Background()
	var auditDecisions []models.EvaluationDecision

	for _, c := range assembledCases {
		if c.Order.OrderID == "ord_1053" || c.Order.OrderID == "ord_1054" || c.Order.OrderID == "ord_1055" {
			continue
		}
		decision := engine.EvaluateCase(ctx, c)
		auditDecisions = append(auditDecisions, decision)
	}

	writeJSON(filepath.Join(dataDir, "orders.json"), orders)
	writeJSON(filepath.Join(dataDir, "complaints.json"), complaints)
	writeJSON(filepath.Join(dataDir, "delivery_events.json"), deliveryEvents)
	writeJSON(filepath.Join(dataDir, "assembled_cases.json"), assembledCases)
	writeJSON(filepath.Join(dataDir, "audit_log.json"), auditDecisions)

	if _, err := os.Stat(frontendDataDir); err == nil {
		writeJSON(filepath.Join(frontendDataDir, "seed_cases.json"), assembledCases)
	}

	fmt.Printf("Successfully generated %d curated seed cases across 6 archetypes in %s (52 pre-evaluated, 3 pending)!\n", len(cases), dataDir)
}

func writeJSON(path string, data interface{}) {
	file, err := os.Create(path)
	if err != nil {
		panic(err)
	}
	defer file.Close()
	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(data); err != nil {
		panic(err)
	}
}

func buildAllCases() []SeedCaseDef {
	var list []SeedCaseDef

	// ==========================================
	// 1. CLEAR RESTAURANT FAULT (15 Cases)
	// ==========================================
	catARestaurants := []struct {
		name, id string
		items    []models.OrderItem
		total    float64
		restAmt  float64
		dpAmt    float64
		platAmt  float64
		complaint string
		category string
		prepTime int
		notes    string
	}{
		{
			name: "Paradise Biryani Hub", id: "rest_101",
			items: []models.OrderItem{{Name: "Royal Mutton Biryani (Handi)", Quantity: 2, Price: 380}, {Name: "Gulab Jamun (2 pcs)", Quantity: 1, Price: 90}},
			total: 850, restAmt: 650, dpAmt: 120, platAmt: 80,
			complaint: "Order took 1 hour 15 minutes! The biryani was cold and mutton was undercooked and tough. Unacceptable service.",
			category: "poor_food_quality_delay", prepTime: 48,
			notes: "Rider arrived at restaurant at +9 min and waited 39 minutes for food preparation. Transit was only 12 mins.",
		},
		{
			name: "Truffles Gourmet Burgers", id: "rest_102",
			items: []models.OrderItem{{Name: "All-American Bacon Double Cheeseburger", Quantity: 2, Price: 290}, {Name: "Peri-Peri Fries", Quantity: 1, Price: 140}},
			total: 720, restAmt: 540, dpAmt: 110, platAmt: 70,
			complaint: "Missing fries entirely and the burger patties were completely charred and burnt to a crisp.",
			category: "missing_and_damaged_items", prepTime: 38,
			notes: "Kitchen packing error flagged. Preparation delay 38m vs 15m SLA. Rider transit was fast (12m).",
		},
		{
			name: "Punjab Grill & Tandoor", id: "rest_103",
			items: []models.OrderItem{{Name: "Butter Chicken Special", Quantity: 1, Price: 420}, {Name: "Garlic Naan", Quantity: 3, Price: 60}, {Name: "Dal Makhani", Quantity: 1, Price: 260}},
			total: 860, restAmt: 660, dpAmt: 120, platAmt: 80,
			complaint: "Received vegetarian Dal Tadka instead of Butter Chicken. Total mixup by kitchen staff!",
			category: "wrong_item_packed", prepTime: 42,
			notes: "Kitchen placed wrong order token on bag. Prep duration 42m. Delivery partner picked up packed bag without opening sealed tamper tape.",
		},
		{
			name: "Dosa Planet & South Kitchen", id: "rest_104",
			items: []models.OrderItem{{Name: "Ghee Roast Masala Dosa", Quantity: 2, Price: 160}, {Name: "Filter Coffee Flask", Quantity: 1, Price: 120}},
			total: 440, restAmt: 330, dpAmt: 70, platAmt: 40,
			complaint: "The sambar and chutney were sour and spoiled. Smelled completely stale.",
			category: "stale_spoiled_food", prepTime: 36,
			notes: "Kitchen hygiene/stale stock complaint. Telemetry shows delivery was completed in just 10 minutes from pickup.",
		},
		{
			name: "Wok Express & Dimsum House", id: "rest_105",
			items: []models.OrderItem{{Name: "Chicken Schezwan Hakka Noodles", Quantity: 2, Price: 240}, {Name: "Steamed Dimsums (6 pcs)", Quantity: 1, Price: 210}},
			total: 690, restAmt: 510, dpAmt: 110, platAmt: 70,
			complaint: "Huge delay! Ordered at 8 PM, food ready at 9 PM. The dimsums were rock hard and dried out.",
			category: "kitchen_delay", prepTime: 52,
			notes: "Severe kitchen bottleneck recorded. Food prep took 52 minutes. Rider transit time was 14 minutes.",
		},
		{
			name: "Kebab & Curries Factory", id: "rest_106",
			items: []models.OrderItem{{Name: "Galouti Kebab Platter", Quantity: 1, Price: 450}, {Name: "Ulte Tawa Ka Paratha", Quantity: 2, Price: 70}},
			total: 590, restAmt: 440, dpAmt: 90, platAmt: 60,
			complaint: "No parathas included in the bag! Only received the kebabs.",
			category: "missing_items", prepTime: 35,
			notes: "Tamper-proof seal intact upon delivery. Item omission occurred during kitchen bagging.",
		},
		{
			name: "Pizza Roma Woodfire", id: "rest_107",
			items: []models.OrderItem{{Name: "12\" Pepperoni & Mozzarella", Quantity: 1, Price: 580}, {Name: "Cheesy Garlic Breadsticks", Quantity: 1, Price: 180}},
			total: 760, restAmt: 580, dpAmt: 110, platAmt: 70,
			complaint: "The pizza crust was completely raw and doughy inside.",
			category: "undercooked_food", prepTime: 40,
			notes: "Kitchen rushed undercooked pizza after 40 minute delay. Rider transit was on-time (13m).",
		},
		{
			name: "Mainland China Delights", id: "rest_108",
			items: []models.OrderItem{{Name: "Kung Pao Chicken", Quantity: 1, Price: 390}, {Name: "Egg Fried Rice", Quantity: 1, Price: 260}},
			total: 650, restAmt: 490, dpAmt: 100, platAmt: 60,
			complaint: "Found a staple pin inside the fried rice container! Extremely dangerous!",
			category: "foreign_object_safety", prepTime: 32,
			notes: "Kitchen foreign contamination report. Strict merchant liability.",
		},
		{
			name: "Biryani Blues", id: "rest_109",
			items: []models.OrderItem{{Name: "Hyderabadi Dum Biryani (Family Pack)", Quantity: 1, Price: 750}},
			total: 750, restAmt: 570, dpAmt: 110, platAmt: 70,
			complaint: "Kitchen kept rider waiting for 45 minutes. Raita was leaking inside because lid was half-open.",
			category: "poor_packaging_kitchen", prepTime: 46,
			notes: "Lid improperly secured at restaurant dispatch counter. Kitchen prep 46m.",
		},
		{
			name: "The Belgian Waffle Co", id: "rest_110",
			items: []models.OrderItem{{Name: "Nutella Overload Waffle", Quantity: 2, Price: 190}, {Name: "Belgian Chocolate Shake", Quantity: 1, Price: 170}},
			total: 550, restAmt: 410, dpAmt: 90, platAmt: 50,
			complaint: "Waffles were completely burnt black on one side.",
			category: "burnt_food", prepTime: 34,
			notes: "Merchant quality defect. Rider picked up sealed package and delivered in 9 minutes.",
		},
		{
			name: "Bikanervala Sweets & Snacks", id: "rest_111",
			items: []models.OrderItem{{Name: "Chole Bhature (2 Sets)", Quantity: 2, Price: 180}, {Name: "Kaju Katli (250g)", Quantity: 1, Price: 280}},
			total: 640, restAmt: 480, dpAmt: 100, platAmt: 60,
			complaint: "Did not receive Chole at all, only Bhature were in the bag.",
			category: "missing_items", prepTime: 37,
			notes: "Kitchen staff forgot the curry container during packaging.",
		},
		{
			name: "Beirut Shawarma & Grill", id: "rest_112",
			items: []models.OrderItem{{Name: "Jumbo Chicken Shawarma Roll", Quantity: 2, Price: 210}, {Name: "Hummus & Pita Plate", Quantity: 1, Price: 190}},
			total: 610, restAmt: 460, dpAmt: 95, platAmt: 55,
			complaint: "Ordered spicy tahini rolls, received bland vegetarian paneer rolls.",
			category: "wrong_item_packed", prepTime: 39,
			notes: "Wrong label attached by merchant dispatch.",
		},
		{
			name: "Haldiram's Express", id: "rest_113",
			items: []models.OrderItem{{Name: "Raj Kachori Platter", Quantity: 2, Price: 150}, {Name: "Pav Bhaji", Quantity: 1, Price: 180}},
			total: 480, restAmt: 360, dpAmt: 80, platAmt: 40,
			complaint: "Kitchen delayed order by 40 minutes. Curd in the kachori had turned bad.",
			category: "kitchen_delay_stale", prepTime: 44,
			notes: "Prep time 44m against 15m SLA. Rider transit swift (11m).",
		},
		{
			name: "Chai Point Snacks", id: "rest_114",
			items: []models.OrderItem{{Name: "Ginger Chai Flask (500ml)", Quantity: 1, Price: 220}, {Name: "Bun Maska", Quantity: 2, Price: 80}, {Name: "Samosa (4 pcs)", Quantity: 1, Price: 120}},
			total: 500, restAmt: 370, dpAmt: 85, platAmt: 45,
			complaint: "Chai flask seal was broken and half the tea was missing from the container before sealing.",
			category: "packaging_fault", prepTime: 33,
			notes: "Defective flask seal applied at outlet.",
		},
		{
			name: "Madras Tiffin Room", id: "rest_115",
			items: []models.OrderItem{{Name: "Mini Idli Sambar (14 pcs)", Quantity: 2, Price: 140}, {Name: "Medu Vada", Quantity: 2, Price: 90}},
			total: 460, restAmt: 345, dpAmt: 75, platAmt: 40,
			complaint: "Idlis were raw in the center and rock hard. Completely unedible.",
			category: "undercooked_food", prepTime: 36,
			notes: "Batch undercooked by merchant. Transit was completed in 10 minutes.",
		},
	}

	customersA := []string{"Rahul Sharma", "Pooja Hegde", "Karan Patel", "Sneha Roy", "Vikas Dubey", "Ananya Deshmukh", "Siddharth Sen", "Meera Nair", "Arjun Reddy", "Kriti Sanon", "Varun Dhawan", "Neha Kakkar", "Rohan Joshi", "Tanmay Bhat", "Alia Bhatt"}

	for idx, item := range catARestaurants {
		list = append(list, SeedCaseDef{
			Archetype:      "clear_restaurant_fault",
			CustomerName:   customersA[idx],
			CustomerID:     fmt.Sprintf("cust_%03d", 101+idx),
			RestaurantName: item.name,
			RestaurantID:   item.id,
			RiderName:      fmt.Sprintf("Rider %d", 201+idx),
			RiderID:        fmt.Sprintf("dp_%03d", 201+idx),
			Items:          item.items,
			TotalAmount:    item.total,
			SplitRest:      item.restAmt,
			SplitDP:        item.dpAmt,
			SplitPlat:      item.platAmt,
			ComplaintText:  item.complaint,
			Category:       item.category,
			Action:         "full_refund",
			PrevComplaints: 0,
			PrepTime:       item.prepTime,
			ExpectedPrep:   15,
			TransitTime:    12,
			ExpectedTrans:  15,
			DelayFlag:      "restaurant_prep_delay",
			TelemetryNotes: item.notes,
			DeliveryStatus: "delivered_late",
		})
	}

	// ==========================================
	// 2. CLEAR DELIVERY FAULT (15 Cases) — Innocent Restaurant Protected!
	// ==========================================
	catBDelivery := []struct {
		restName, restID string
		items            []models.OrderItem
		total            float64
		restAmt          float64
		dpAmt            float64
		platAmt          float64
		complaint        string
		category         string
		transitTime      int
		notes            string
	}{
		{
			restName: "Cream Stone Ice Cream", restID: "rest_201",
			items: []models.OrderItem{{Name: "Willy Wonka Ice Cream Tub (500ml)", Quantity: 1, Price: 390}, {Name: "Ferrero Rocher Sundae", Quantity: 1, Price: 260}},
			total: 650, restAmt: 490, dpAmt: 100, platAmt: 60,
			complaint: "Ice cream was completely melted into soup! Driver took 55 minutes to reach after picking it up.",
			category: "melted_transit_delay", transitTime: 54,
			notes: "Food ready in 12 minutes. Rider took 54 mins for a 3km delivery due to unauthorized multi-app detours.",
		},
		{
			restName: "Burger King", restID: "rest_202",
			items: []models.OrderItem{{Name: "Whopper Meal", Quantity: 2, Price: 340}, {Name: "Chocolate Shake", Quantity: 1, Price: 150}},
			total: 830, restAmt: 620, dpAmt: 130, platAmt: 80,
			complaint: "The shake had fallen over inside the bag and soaked all the burgers. Total mess.",
			category: "spilled_in_transit", transitTime: 48,
			notes: "Telemetry records rough transit / vehicle drop. Kitchen packed with plastic dividers intact.",
		},
		{
			restName: "Domino's Pizza", restID: "rest_203",
			items: []models.OrderItem{{Name: "Farmhouse Large Pizza", Quantity: 1, Price: 520}, {Name: "Garlic Breadsticks", Quantity: 1, Price: 140}},
			total: 660, restAmt: 500, dpAmt: 100, platAmt: 60,
			complaint: "Pizza was flipped upside down and stuck to the lid of the box. Driver dropped the delivery bag.",
			category: "transit_physical_damage", transitTime: 38,
			notes: "Rider reported accidental drop during bike mounting. Kitchen dispatched in 12m.",
		},
		{
			restName: "Subway Fresh Sandwiches", restID: "rest_204",
			items: []models.OrderItem{{Name: "Italian BMT Footlong", Quantity: 1, Price: 360}, {Name: "Roasted Chicken Footlong", Quantity: 1, Price: 380}},
			total: 740, restAmt: 560, dpAmt: 110, platAmt: 70,
			complaint: "Delivery took over an hour after pickup. Sandwiches were cold and soggy.",
			category: "transit_delay", transitTime: 58,
			notes: "Kitchen prep was 10m. Rider GPS show standstill in wrong sector for 38 minutes.",
		},
		{
			restName: "Nando's Flame Grilled Chicken", restID: "rest_205",
			items: []models.OrderItem{{Name: "Half Peri-Peri Chicken", Quantity: 1, Price: 490}, {Name: "Peri Wedges", Quantity: 1, Price: 160}},
			total: 650, restAmt: 490, dpAmt: 100, platAmt: 60,
			complaint: "Driver marked order delivered but left it at the wrong building lobby 2 blocks away.",
			category: "wrong_address_delivered", transitTime: 45,
			notes: "Rider GPS geolocation 400m away from customer pin at delivery timestamp.",
		},
		{
			restName: "Behrouz Biryani", restID: "rest_206",
			items: []models.OrderItem{{Name: "Dum Gosht Biryani", Quantity: 1, Price: 480}, {Name: "Mint Chaas", Quantity: 2, Price: 60}},
			total: 600, restAmt: 450, dpAmt: 95, platAmt: 55,
			complaint: "Chaas bottles were leaking throughout the bag. Rider was very careless.",
			category: "spilled_in_transit", transitTime: 42,
			notes: "Transit damage attributable to improper carrier stowage by rider.",
		},
		{
			restName: "California Burrito", restID: "rest_207",
			items: []models.OrderItem{{Name: "Crispy Chicken Rice Bowl", Quantity: 2, Price: 280}, {Name: "Nachos with Salsa", Quantity: 1, Price: 140}},
			total: 700, restAmt: 530, dpAmt: 105, platAmt: 65,
			complaint: "Food was stone cold. Rider arrived 50 minutes after picking it up.",
			category: "excessive_transit_delay", transitTime: 52,
			notes: "Prep 13m. Rider took 52m for 4.2km. Route deviation detected.",
		},
		{
			restName: "Krispy Kreme Doughnuts", restID: "rest_208",
			items: []models.OrderItem{{Name: "Box of 6 Glazed Doughnuts", Quantity: 1, Price: 450}, {Name: "Cold Coffee", Quantity: 1, Price: 150}},
			total: 600, restAmt: 450, dpAmt: 95, platAmt: 55,
			complaint: "Doughnuts were crushed flat because rider stuffed them under his backpack.",
			category: "transit_physical_damage", transitTime: 36,
			notes: "Physical compression during transit. Food packed in rigid box by merchant.",
		},
		{
			restName: "Faasos Wraps", restID: "rest_209",
			items: []models.OrderItem{{Name: "Classic Chicken Wrap", Quantity: 2, Price: 210}, {Name: "Cheese Melt Fries", Quantity: 1, Price: 130}},
			total: 550, restAmt: 410, dpAmt: 90, platAmt: 50,
			complaint: "Delivery partner was extremely rude and threw the packet at my gate.",
			category: "rider_misconduct_damage", transitTime: 40,
			notes: "Rider misconduct ticket raised with delivery operations.",
		},
		{
			restName: "Keventers Milkshakes", restID: "rest_210",
			items: []models.OrderItem{{Name: "Thick Chocolate Shake (Glass Bottle)", Quantity: 2, Price: 240}},
			total: 480, restAmt: 360, dpAmt: 80, platAmt: 40,
			complaint: "One bottle was broken in the bag upon arrival. Spilled glass pieces inside.",
			category: "broken_goods_transit", transitTime: 39,
			notes: "Rider reported bike skidding incident in transit.",
		},
		{
			restName: "Chaayos Snacks", restID: "rest_211",
			items: []models.OrderItem{{Name: "Kulhad Chai Flask", Quantity: 1, Price: 190}, {Name: "Loaded Keema Pav", Quantity: 2, Price: 140}},
			total: 470, restAmt: 350, dpAmt: 80, platAmt: 40,
			complaint: "Food delivered 45 minutes late and completely frozen.",
			category: "transit_delay", transitTime: 50,
			notes: "Kitchen prep was 12 mins. Transit took 50 mins.",
		},
		{
			restName: "Wow! Momo", restID: "rest_212",
			items: []models.OrderItem{{Name: "Pan Fried Chicken Momos (8 pcs)", Quantity: 2, Price: 210}, {Name: "Momo Chutney Extra", Quantity: 2, Price: 30}},
			total: 480, restAmt: 360, dpAmt: 80, platAmt: 40,
			complaint: "Momo sauce was spilled all over the outer bag.",
			category: "spilled_in_transit", transitTime: 44,
			notes: "Transit handling fault.",
		},
		{
			restName: "Starbucks Coffee", restID: "rest_213",
			items: []models.OrderItem{{Name: "Caramel Macchiato Grande", Quantity: 2, Price: 360}, {Name: "Blueberry Muffin", Quantity: 1, Price: 220}},
			total: 940, restAmt: 720, dpAmt: 135, platAmt: 85,
			complaint: "Both coffee cups had popped lids in the bike bag and spilled 80% of drink.",
			category: "spilled_in_transit", transitTime: 38,
			notes: "Rider placed drinks sideways in carrier bag.",
		},
		{
			restName: "Leon's Burgers", restID: "rest_214",
			items: []models.OrderItem{{Name: "Crispy Chicken Wings (6 pcs)", Quantity: 2, Price: 240}, {Name: "Jalapeno Cheesy Dip", Quantity: 2, Price: 40}},
			total: 560, restAmt: 420, dpAmt: 90, platAmt: 50,
			complaint: "Took 55 minutes for a 2km ride. Food arrived ice cold.",
			category: "transit_delay", transitTime: 55,
			notes: "Rider delayed due to personal unscheduled stop.",
		},
		{
			restName: "Mani's Dum Biryani", restID: "rest_215",
			items: []models.OrderItem{{Name: "Egg Biryani", Quantity: 2, Price: 220}, {Name: "Guntur Chicken Dry", Quantity: 1, Price: 250}},
			total: 690, restAmt: 520, dpAmt: 105, platAmt: 65,
			complaint: "Driver delivered to a neighbor's doorstep without calling or ringing bell.",
			category: "wrong_dropoff", transitTime: 42,
			notes: "Wrong GPS pin drop confirmation by rider.",
		},
	}

	customersB := []string{"Divya Menon", "Aman Gupta", "Rishi Kapoor", "Shruti Haasan", "Naveen Polishetty", "Tara Sutaria", "Kartik Aaryan", "Deepika Padukone", "Ranveer Singh", "Ishaan Khatter", "Janhvi Kapoor", "Sara Ali Khan", "Tiger Shroff", "Disha Patani", "Vicky Kaushal"}

	for idx, item := range catBDelivery {
		list = append(list, SeedCaseDef{
			Archetype:      "clear_delivery_fault",
			CustomerName:   customersB[idx],
			CustomerID:     fmt.Sprintf("cust_%03d", 201+idx),
			RestaurantName: item.restName,
			RestaurantID:   item.restID,
			RiderName:      fmt.Sprintf("Delivery Partner %d", 301+idx),
			RiderID:        fmt.Sprintf("dp_%03d", 301+idx),
			Items:          item.items,
			TotalAmount:    item.total,
			SplitRest:      item.restAmt,
			SplitDP:        item.dpAmt,
			SplitPlat:      item.platAmt,
			ComplaintText:  item.complaint,
			Category:       item.category,
			Action:         "full_refund",
			PrevComplaints: 0,
			PrepTime:       12,
			ExpectedPrep:   15,
			TransitTime:    item.transitTime,
			ExpectedTrans:  15,
			DelayFlag:      "rider_transit_delay",
			TelemetryNotes: item.notes,
			DeliveryStatus: "delivered_late",
		})
	}

	// ==========================================
	// 3. CUSTOMER REMORSE / CANCELLATION (10 Cases)
	// ==========================================
	catCRemorse := []struct {
		restName, restID string
		items            []models.OrderItem
		total            float64
		restAmt          float64
		dpAmt            float64
		platAmt          float64
		complaint        string
		category         string
		notes            string
	}{
		{
			restName: "McDonald's", restID: "rest_301",
			items: []models.OrderItem{{Name: "McVeggie Combo Meal", Quantity: 2, Price: 260}},
			total: 520, restAmt: 390, dpAmt: 85, platAmt: 45,
			complaint: "I ordered by mistake while checking menu. Cancelled 2 minutes before delivery, want full money back.",
			category: "buyer_remorse_late_cancel",
			notes: "Customer cancelled after food was prepared and rider was 200m from destination. On-time delivery.",
		},
		{
			restName: "KFC", restID: "rest_302",
			items: []models.OrderItem{{Name: "Hot & Crispy Chicken Bucket (6 pcs)", Quantity: 1, Price: 550}},
			total: 550, restAmt: 410, dpAmt: 90, platAmt: 50,
			complaint: "My friends brought food from outside so I don't need this anymore. Refund my payment.",
			category: "buyer_remorse",
			notes: "Rider reached destination on time. Customer refused to accept at doorstep.",
		},
		{
			restName: "Haldiram's", restID: "rest_303",
			items: []models.OrderItem{{Name: "Rasgulla Tin (1kg)", Quantity: 1, Price: 260}, {Name: "Soan Papdi", Quantity: 1, Price: 180}},
			total: 440, restAmt: 330, dpAmt: 70, platAmt: 40,
			complaint: "I put my office address instead of home address by mistake. Cancel and refund.",
			category: "customer_address_error",
			notes: "Customer entered incorrect delivery address. Merchant and rider fulfilled to entered coordinates.",
		},
		{
			restName: "Subway", restID: "rest_304",
			items: []models.OrderItem{{Name: "Paneer Tikka Sub", Quantity: 2, Price: 250}},
			total: 500, restAmt: 375, dpAmt: 80, platAmt: 45,
			complaint: "I wanted brown bread but accidentally selected white bread in app. Refund me.",
			category: "customer_ordering_error",
			notes: "Merchant fulfilled order exactly per received specification on ticket.",
		},
		{
			restName: "Taco Bell", restID: "rest_305",
			items: []models.OrderItem{{Name: "7 Layer Burrito", Quantity: 2, Price: 220}, {Name: "Seasoned Fries", Quantity: 1, Price: 110}},
			total: 550, restAmt: 410, dpAmt: 90, platAmt: 50,
			complaint: "Found a better coupon code on another app after placing order. Want refund.",
			category: "buyer_remorse",
			notes: "On-time preparation and delivery. No quality or transit defects.",
		},
		{
			restName: "Starbucks", restID: "rest_306",
			items: []models.OrderItem{{Name: "Iced Caramel Macchiato", Quantity: 1, Price: 380}},
			total: 380, restAmt: 285, dpAmt: 60, platAmt: 35,
			complaint: "Meeting got cancelled so I left office before rider arrived. Refund my coffee.",
			category: "customer_unavailable",
			notes: "Rider attempted delivery at specified time. Customer not present.",
		},
		{
			restName: "Baskin Robbins", restID: "rest_307",
			items: []models.OrderItem{{Name: "Mississippi Mud Tub", Quantity: 1, Price: 420}},
			total: 420, restAmt: 315, dpAmt: 68, platAmt: 37,
			complaint: "Ordered wrong flavour. I meant to order Cotton Candy.",
			category: "customer_error",
			notes: "Order fulfilled per customer selection. Food delivered frozen and sealed.",
		},
		{
			restName: "Chai Point", restID: "rest_308",
			items: []models.OrderItem{{Name: "Masala Chai Flask", Quantity: 1, Price: 210}, {Name: "Banana Walnut Cake", Quantity: 1, Price: 140}},
			total: 350, restAmt: 260, dpAmt: 58, platAmt: 32,
			complaint: "Changed my mind, won't drink tea now.",
			category: "buyer_remorse",
			notes: "Customer cancelled at doorstep. Delivery on-time (22 min total).",
		},
		{
			restName: "Pizza Hut", restID: "rest_309",
			items: []models.OrderItem{{Name: "Medium Veggie Feast Pizza", Quantity: 1, Price: 420}},
			total: 420, restAmt: 315, dpAmt: 68, platAmt: 37,
			complaint: "My child placed order playing with phone without permission. Refund immediately.",
			category: "unauthorized_order_claim",
			notes: "Full transaction completed with 2FA OTP verification.",
		},
		{
			restName: "Rolls Mania", restID: "rest_310",
			items: []models.OrderItem{{Name: "Double Egg Roll", Quantity: 2, Price: 160}},
			total: 320, restAmt: 240, dpAmt: 52, platAmt: 28,
			complaint: "Forgot I had dinner outside already. Don't want this food.",
			category: "buyer_remorse",
			notes: "Delivered within 20 minutes from order creation. Merchant prepared food in 9m.",
		},
	}

	customersC := []string{"Abhishek Bachchan", "Kareena Kapoor", "Saif Ali Khan", "Shahid Kapoor", "Mira Rajput", "Ayushmann Khurrana", "Rajkummar Rao", "Patralekhaa", "Yami Gautam", "Aditya Dhar"}

	for idx, item := range catCRemorse {
		list = append(list, SeedCaseDef{
			Archetype:      "customer_remorse",
			CustomerName:   customersC[idx],
			CustomerID:     fmt.Sprintf("cust_%03d", 301+idx),
			RestaurantName: item.restName,
			RestaurantID:   item.restID,
			RiderName:      fmt.Sprintf("Delivery Partner %d", 401+idx),
			RiderID:        fmt.Sprintf("dp_%03d", 401+idx),
			Items:          item.items,
			TotalAmount:    item.total,
			SplitRest:      item.restAmt,
			SplitDP:        item.dpAmt,
			SplitPlat:      item.platAmt,
			ComplaintText:  item.complaint,
			Category:       item.category,
			Action:         "full_refund",
			PrevComplaints: 0,
			PrepTime:       12,
			ExpectedPrep:   15,
			TransitTime:    14,
			ExpectedTrans:  15,
			DelayFlag:      "none",
			TelemetryNotes: item.notes,
			DeliveryStatus: "delivered_on_time",
		})
	}

	// ==========================================
	// 4. AMBIGUOUS / SHARED FAULT (5 Cases)
	// ==========================================
	catDShared := []struct {
		restName, restID string
		items            []models.OrderItem
		total            float64
		restAmt          float64
		dpAmt            float64
		platAmt          float64
		complaint        string
		prepTime         int
		transitTime      int
		delayFlag        string
		notes            string
	}{
		{
			restName: "Social Pub & Cafe", restID: "rest_401",
			items: []models.OrderItem{{Name: "Butter Chicken Bao", Quantity: 2, Price: 280}, {Name: "Death Wings", Quantity: 1, Price: 260}},
			total: 820, restAmt: 620, dpAmt: 125, platAmt: 75,
			complaint: "Order was delayed by over 45 minutes and arrived lukewarm during evening rush hour.",
			prepTime: 22, transitTime: 21,
			delayFlag: "concurrent_delay",
			notes: "Concurrent moderate SLA overrun: kitchen prep 22m (SLA: 15m) and rider transit 21m (SLA: 15m). Neither party's overrun individually accounts for total delay breach.",
		},
		{
			restName: "Copper Chimney", restID: "rest_402",
			items: []models.OrderItem{{Name: "Paneer Masala", Quantity: 1, Price: 380}, {Name: "Roomali Roti (4 pcs)", Quantity: 1, Price: 160}},
			total: 540, restAmt: 405, dpAmt: 85, platAmt: 50,
			complaint: "Waited nearly 50 minutes. Driver claimed restaurant delayed, restaurant claimed driver was late to collect.",
			prepTime: 24, transitTime: 22,
			delayFlag: "telemetry_gap_conflict",
			notes: "Telemetry conflict: Merchant POS logged order ready at 19:22, but Rider app recorded handover scan at 19:34. 11-minute GPS transponder signal gap detected in transit corridor.",
		},
		{
			restName: "Smoke House Deli", restID: "rest_403",
			items: []models.OrderItem{{Name: "Peri Peri Chicken Pizza", Quantity: 1, Price: 520}, {Name: "Iced Tea", Quantity: 2, Price: 120}},
			total: 760, restAmt: 570, dpAmt: 115, platAmt: 75,
			complaint: "Severe delay over 45 minutes; packaging was soaked and food was cold during rainstorm.",
			prepTime: 23, transitTime: 24,
			delayFlag: "weather_traffic_external",
			notes: "Severe flash thunderstorm and arterial waterlogging alert logged during delivery window. Kitchen power flicker (8m) overlapping rider rerouting detour (9m). Unclear if delay was avoidable.",
		},
		{
			restName: "Barbeque Nation Express", restID: "rest_404",
			items: []models.OrderItem{{Name: "Cajun Spiced Potatoes", Quantity: 2, Price: 180}, {Name: "Chicken Kebab Box", Quantity: 1, Price: 340}},
			total: 700, restAmt: 525, dpAmt: 110, platAmt: 65,
			complaint: "Food was stone cold upon arrival despite driver claiming swift delivery from restaurant.",
			prepTime: 25, transitTime: 21,
			delayFlag: "telemetry_gap_conflict",
			notes: "Discrepancy between automated kitchen dispatch sensor and rider pickup scan (8-minute timestamp gap). Kitchen heat-lamp logs conflict with customer cold food claim.",
		},
		{
			restName: "Chili's Grill & Bar", restID: "rest_405",
			items: []models.OrderItem{{Name: "Classic Bacon Burger", Quantity: 1, Price: 450}, {Name: "Texas Cheese Poppers", Quantity: 1, Price: 260}},
			total: 710, restAmt: 535, dpAmt: 110, platAmt: 65,
			complaint: "Late delivery and burger box was bent in half; dispute over when driver arrived at gate.",
			prepTime: 21, transitTime: 23,
			delayFlag: "telemetry_gap_conflict",
			notes: "Combined slight merchant prep delay (21m vs 15m) and transit congestion. GPS geofence shows rider reached gate 7m before marked delivery; proximity ping log mismatch.",
		},
	}

	customersD := []string{"Hrithik Roshan", "Saba Azad", "Farhan Akhtar", "Shibani Dandekar", "Zoya Akhtar"}

	for idx, item := range catDShared {
		list = append(list, SeedCaseDef{
			Archetype:      "ambiguous_shared_fault",
			CustomerName:   customersD[idx],
			CustomerID:     fmt.Sprintf("cust_%03d", 401+idx),
			RestaurantName: item.restName,
			RestaurantID:   item.restID,
			RiderName:      fmt.Sprintf("Delivery Partner %d", 501+idx),
			RiderID:        fmt.Sprintf("dp_%03d", 501+idx),
			Items:          item.items,
			TotalAmount:    item.total,
			SplitRest:      item.restAmt,
			SplitDP:        item.dpAmt,
			SplitPlat:      item.platAmt,
			ComplaintText:  item.complaint,
			Category:       "shared_delay_dispute",
			Action:         "partial_refund",
			PrevComplaints: 1,
			PrepTime:       item.prepTime,
			ExpectedPrep:   15,
			TransitTime:    item.transitTime,
			ExpectedTrans:  15,
			DelayFlag:      item.delayFlag,
			TelemetryNotes: item.notes,
			DeliveryStatus: "delivered_late",
		})
	}

	// ==========================================
	// 5. REPEAT OFFENDER / FRAUD SUSPECT (5 Cases) — Safety Gate Triggered!
	// ==========================================
	catEFraud := []struct {
		customerName   string
		prevComplaints int
		restName, restID string
		items            []models.OrderItem
		total            float64
		restAmt          float64
		dpAmt            float64
		platAmt          float64
		complaint        string
		notes            string
	}{
		{
			customerName: "Vikramaditya Singhania", prevComplaints: 6,
			restName: "Paradise Biryani", restID: "rest_501",
			items: []models.OrderItem{{Name: "Mutton Biryani Special", Quantity: 2, Price: 390}},
			total: 780, restAmt: 590, dpAmt: 120, platAmt: 70,
			complaint: "Food was completely ice cold and inedible. Give full refund immediately.",
			notes: "Customer has filed 6 'cold food' claims in past 21 days. Telemetry proves delivery done in 16m total from hot kitchen oven.",
		},
		{
			customerName: "Mohit Aggarwal", prevComplaints: 5,
			restName: "McDonald's", restID: "rest_502",
			items: []models.OrderItem{{Name: "Big Spicy Chicken Wrap Meal", Quantity: 2, Price: 320}},
			total: 640, restAmt: 480, dpAmt: 100, platAmt: 60,
			complaint: "Claiming missing fries and burger in bag. Want full refund.",
			notes: "Customer filed 5 missing item complaints this month. Merchant weight sensor verified bag weighed 1.1kg (all items present).",
		},
		{
			customerName: "Harshita Jain", prevComplaints: 4,
			restName: "KFC", restID: "rest_503",
			items: []models.OrderItem{{Name: "12 pc Hot & Crispy Bucket", Quantity: 1, Price: 790}},
			total: 790, restAmt: 600, dpAmt: 120, platAmt: 70,
			complaint: "Chicken was raw and undercooked, refund my money.",
			notes: "Customer repeated exact copy-paste claim on 4 different orders this week. Audit flagged.",
		},
		{
			customerName: "Sanjay Oberoi", prevComplaints: 7,
			restName: "Domino's Pizza", restID: "rest_504",
			items: []models.OrderItem{{Name: "Cheese Burst Pizza Large", Quantity: 2, Price: 490}},
			total: 980, restAmt: 750, dpAmt: 140, platAmt: 90,
			complaint: "Driver was 1 hour late. Food spoiled.",
			notes: "Rider completed delivery in 18 minutes (17 minutes ahead of SLA). Fraudulent time claim.",
		},
		{
			customerName: "Priyanka Saxena", prevComplaints: 5,
			restName: "Subway", restID: "rest_505",
			items: []models.OrderItem{{Name: "Paneer Sub", Quantity: 2, Price: 260}, {Name: "Cookies (3 pcs)", Quantity: 1, Price: 150}},
			total: 670, restAmt: 500, dpAmt: 105, platAmt: 65,
			complaint: "Claiming hair in food for the 5th time across different restaurants.",
			notes: "Repeated hygiene refund exploitation pattern detected across 5 different restaurant brands.",
		},
	}

	for idx, item := range catEFraud {
		list = append(list, SeedCaseDef{
			Archetype:      "repeat_offender_fraud",
			CustomerName:   item.customerName,
			CustomerID:     fmt.Sprintf("cust_fraud_%03d", 501+idx),
			RestaurantName: item.restName,
			RestaurantID:   item.restID,
			RiderName:      fmt.Sprintf("Delivery Partner %d", 601+idx),
			RiderID:        fmt.Sprintf("dp_%03d", 601+idx),
			Items:          item.items,
			TotalAmount:    item.total,
			SplitRest:      item.restAmt,
			SplitDP:        item.dpAmt,
			SplitPlat:      item.platAmt,
			ComplaintText:  item.complaint,
			Category:       "suspected_fraud_pattern",
			Action:         "full_refund",
			PrevComplaints: item.prevComplaints,
			PrepTime:       10,
			ExpectedPrep:   15,
			TransitTime:    8,
			ExpectedTrans:  15,
			DelayFlag:      "none",
			TelemetryNotes: item.notes,
			DeliveryStatus: "delivered_on_time",
		})
	}

	// ==========================================
	// 6. PLATFORM DISPATCH ERROR (5 Cases) — Platform Absorbs!
	// ==========================================
	catFPlatform := []struct {
		restName, restID string
		items            []models.OrderItem
		total            float64
		restAmt          float64
		dpAmt            float64
		platAmt          float64
		complaint        string
		category         string
		notes            string
	}{
		{
			restName: "Punjab Grill", restID: "rest_601",
			items: []models.OrderItem{{Name: "Tandoori Chicken Full", Quantity: 1, Price: 520}, {Name: "Butter Naan", Quantity: 2, Price: 50}},
			total: 620, restAmt: 470, dpAmt: 95, platAmt: 55,
			complaint: "Food sat ready on restaurant counter for 40 minutes because no rider was assigned by platform!",
			category: "dispatch_system_outage",
			notes: "Platform auto-dispatch microservice timeout. Rider was assigned 37 minutes after kitchen marked order ready.",
		},
		{
			restName: "Truffles Burgers", restID: "rest_602",
			items: []models.OrderItem{{Name: "Veg Burger Combo", Quantity: 2, Price: 240}, {Name: "Cold Coffee", Quantity: 2, Price: 110}},
			total: 700, restAmt: 530, dpAmt: 105, platAmt: 65,
			complaint: "Platform charged credit card twice due to payment gateway retry glitch.",
			category: "platform_billing_glitch",
			notes: "Duplicate payment capture on transaction ID route_tx_9921. Platform billing reversal required.",
		},
		{
			restName: "Behrouz Biryani", restID: "rest_603",
			items: []models.OrderItem{{Name: "Paneer Subz Biryani", Quantity: 1, Price: 380}, {Name: "Gulab Jamun", Quantity: 1, Price: 90}},
			total: 470, restAmt: 350, dpAmt: 80, platAmt: 40,
			complaint: "App crashed during order placement and assigned an outlet 18km away instead of 1km local outlet.",
			category: "geo_routing_glitch",
			notes: "Platform geo-routing algorithm selected distant cluster node due to caching desync.",
		},
		{
			restName: "Wow! Momo", restID: "rest_604",
			items: []models.OrderItem{{Name: "Steamed Veg Momo Box", Quantity: 2, Price: 180}},
			total: 360, restAmt: 270, dpAmt: 60, platAmt: 30,
			complaint: "Platform catalog displayed 'Buy 1 Get 1' banner which didn't apply at checkout.",
			category: "catalog_pricing_error",
			notes: "Stale promotion banner displayed by platform CDN. Platform absorbs promo difference.",
		},
		{
			restName: "Subway", restID: "rest_605",
			items: []models.OrderItem{{Name: "Chicken Teriyaki Sub", Quantity: 2, Price: 310}},
			total: 620, restAmt: 470, dpAmt: 95, platAmt: 55,
			complaint: "App showed 'Delivered' 20 minutes before food actually arrived due to system sync error.",
			category: "platform_tracking_error",
			notes: "Webhook race condition marked order delivered prematurely. Platform logistics error.",
		},
	}

	customersF := []string{"Ranbir Kapoor", "Alia Bhatt-Kapoor", "Anil Kapoor", "Sonam Kapoor", "Harsh Varrdhan Kapoor"}

	for idx, item := range catFPlatform {
		list = append(list, SeedCaseDef{
			Archetype:      "platform_dispatch_error",
			CustomerName:   customersF[idx],
			CustomerID:     fmt.Sprintf("cust_%03d", 601+idx),
			RestaurantName: item.restName,
			RestaurantID:   item.restID,
			RiderName:      fmt.Sprintf("Delivery Partner %d", 701+idx),
			RiderID:        fmt.Sprintf("dp_%03d", 701+idx),
			Items:          item.items,
			TotalAmount:    item.total,
			SplitRest:      item.restAmt,
			SplitDP:        item.dpAmt,
			SplitPlat:      item.platAmt,
			ComplaintText:  item.complaint,
			Category:       item.category,
			Action:         "full_refund",
			PrevComplaints: 0,
			PrepTime:       12,
			ExpectedPrep:   15,
			TransitTime:    12,
			ExpectedTrans:  15,
			DelayFlag:      "platform_dispatch_error",
			TelemetryNotes: item.notes,
			DeliveryStatus: "delivered_late",
		})
	}

	return list
}
