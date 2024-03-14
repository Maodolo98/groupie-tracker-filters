package filter

import (
	"fmt"
	t "gp/getters"
	m "gp/structure"
	"os"
	"strconv"
	"strings"
	"time"
)

func FilterCD(min, max int) []string {
	// Endpoint pour obtenir les artistes depuis l'API
	artists, err := t.GetArtiste("https://groupietrackers.herokuapp.com/api/artists")
	if err != nil {
		os.Exit(0)
	}
	if max < min {
		min, max = max, min
	}
	a := []string{}
	for _, v := range artists {
		if v.CreationDate >= min && v.CreationDate <= max {
			a = append(a, v.Name)
		}
	}
	return a
}

func FilterMem(a []string) []string {
	// Endpoint pour obtenir les artistes depuis l'API
	artists, err := t.GetArtiste("https://groupietrackers.herokuapp.com/api/artists")
	if err != nil {
		os.Exit(0)
	}
	b := []int{}
	for _, v := range a {
		i, _ := strconv.Atoi(v)
		b = append(b, i)
	}
	c := []string{}
	for _, v := range b {
		for _, g := range artists {
			if len(g.Members) == v {
				c = append(c, g.Name)
			}
		}
	}
	return c
}

func FilterFA(from, to string) []string {
	// Endpoint pour obtenir les artistes depuis l'API
	artists, err := t.GetArtiste("https://groupietrackers.herokuapp.com/api/artists")
	if err != nil {
		os.Exit(0)
	}
	a := []string{}
	date1, e1 := time.Parse("2006-01-02", from)
	date2, e2 := time.Parse("2006-01-02", to)
	fmt.Println("fromFA:", date1)
	fmt.Println("toFA:", date2)
	if e1 != nil || e2 != nil {
		fmt.Println("Time parse problem")
	}
	if date2.Before(date1) {
		date1, date2 = date2, date1
	}
	for _, v := range artists {
		FAdate, e3 := time.Parse("02-01-2006", v.FirstAlbum)
		if e3 != nil {
			fmt.Println("FADate parse problem")
		}
		if date2.After(FAdate) && date1.Before(FAdate) {
			fmt.Println(date1, "<", FAdate, "<", date2)
			a = append(a, v.Name)
		} else {
			fmt.Println("ELSE:")
			fmt.Println(date1, "<", FAdate, "<", date2)
		}
	}
	return a
}

func FilterLoc(a string) []string {

	var tab []m.Location
	for i := 1; i <= 52; i++ {
		location, err1 := t.GetLocation("https://groupietrackers.herokuapp.com/api/locations/" + strconv.Itoa(i))
		if err1 != nil {
			fmt.Println(err1)
			os.Exit(0)
		}

		tab = append(tab, location)
	}

	b := []string{}
	for _, artist := range tab {
		for key := range artist.Locations {
			fmt.Println("------------------6",key)
			if SearchWord(strings.ToLower(string(key)), strings.ToLower(a)) {
				
				b = append(b, artist.Locations...)
			}
		}
	}
	return b
}
