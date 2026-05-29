// Canonical TMSX hotel API flow against the public sandbox, in <30 lines of Go.
//
// Run from sdk/go/:
//   go run ./examples/canonical-flow
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	tmsx "github.com/tourmind-com/tmsx-go"
	"github.com/tourmind-com/tmsx-go/hotel"
)

func main() {
	client, err := tmsx.NewClient(
		tmsx.WithAgentCode("tms_test"),
		tmsx.WithUsername("tms_test"),
		tmsx.WithPassword("tms_test"),
		tmsx.WithBaseURL("http://developers.tourmind.cn"),
	)
	if err != nil {
		log.Fatalf("new client: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	// 1) List regions filtered by country.
	regions, err := client.Hotel.ListRegions(ctx, &hotel.ListRegionsRequest{CountryCode: "CN"})
	if err != nil {
		log.Fatalf("list regions: %v", err)
	}
	if regions.RegionListResult == nil || len(regions.RegionListResult.Regions) == 0 {
		log.Fatalf("no regions returned")
	}
	sample := regions.RegionListResult.Regions[0]
	fmt.Printf("region: id=%s name=%s\n", sample.RegionID, sample.Name)

	// 2) Search a known sandbox hotel ~30 days out.
	future := func(offsetDays int) string {
		return time.Now().AddDate(0, 0, offsetDays).UTC().Format("2006-01-02")
	}
	hotels, err := client.Hotel.SearchHotel(ctx, &hotel.SearchHotelRequest{
		CheckIn:    future(30),
		CheckOut:   future(31),
		HotelCodes: []int{766917},
		PaxRooms:   []hotel.PaxRoom{{Adults: 1, Children: 0, RoomCount: 1}},
	})
	if err != nil {
		log.Fatalf("search hotel: %v", err)
	}
	fmt.Printf("hotel: returned %d hotels\n", len(hotels.Hotels))
	fmt.Println("canonical-flow: ok")
}
