package handlers

import (
	"fmt"
	"net/http"
	"strconv"
	"time"
)

func Filter(req *http.Request) []string {
	req.ParseForm()

	fromCD, e1 := strconv.Atoi(req.FormValue("fromCD"))
	toCD, e2 := strconv.Atoi(req.FormValue("toCD"))
	if e1 != nil {
		fromCD = 1957
	}
	if e2 != nil {
		toCD = 2020
	}
	fmt.Println("fromCD:", fromCD)
	fmt.Println("toCD:", toCD)

	f1 := FilterCD(fromCD, toCD)
	fmt.Println("f1:", f1)

	memNum := req.Form["member"]
	f2 := FilterMem(memNum)
	fmt.Println("memNum:", memNum)
	if len(memNum) == 0 {
		f2 = f1
	}
	fmt.Println("f2:", f2)

	fromFA := req.FormValue("fromFA")
	toFA := req.FormValue("toFA")
	if fromFA == "" {
		fromFA = "1957-01-01"
	}
	if toFA == "" {
		toFA = "2025-01-01"
	}
	f3 := FilterFA(fromFA, toFA)
	fmt.Println("f3:", f3)

	loc := req.FormValue("location")
	fmt.Println("loc:", loc)
	f4 := FilterLoc(loc)
	if loc == "" {
		f4 = f1
	}
	fmt.Println("f4:", f4)

	result := []Artists{}
	for _, v := range AllData {
		if HasString(f1, v.Name) && HasString(f2, v.Name) && HasString(f3, v.Name) && HasString(f4, v.Name) {
			result = append(result, v)
		}
	}
	return result
}

func FilterCD(min, max int) []string {
	if max < min {
		min, max = max, min
	}
	a := []string{}
	for _, v := range AllData {
		if v.CreationDate >= min && v.CreationDate <= max {
			a = append(a, v.Name)
		}
	}
	return a
}

func FilterMem(a []string) []string {
	b := []int{}
	for _, v := range a {
		i, _ := strconv.Atoi(v)
		b = append(b, i)
	}
	c := []string{}
	for _, v := range b {
		for _, g := range AllData {
			if len(g.Members) == v {
				c = append(c, g.Name)
			}
		}
	}
	return c
}

func FilterFA(from, to string) []string {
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
	for _, v := range AllData {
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
	b := []string{}
	for _, artist := range AllData {
		for key := range artist.Concerts {
			if SearchWord(key, a) {
				b = append(b, artist.Name)
			}
		}
	}
	return b
}

func SearchWord(s string, toFind string) bool {
	for i := 0; i <= len(s)-len(toFind); i++ {
		if toFind == s[i:i+len(toFind)] {
			return true
		}
	}
	return false
}

func HasString(ar []string, a string) bool {
	for _, v := range ar {
		if v == a {
			return true
		}
	}
	return false
}
