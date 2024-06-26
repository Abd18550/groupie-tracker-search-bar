package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"net/http"
	"strconv"
	"strings"
)

var groups []group

type concertlineup struct {
	Location string
	Dates    []string
}
type Errors struct {
	Status  int
	Message string
}

type group struct {
	ID           int
	Image        string
	Name         string
	Members      []string
	FirstAlbum   string
	CreationDate string
	Concerts     []concertlineup
	Type         string
}

func main() {
	parseAPI()

	groups[20].Image = "https://upload.wikimedia.org/wikipedia/commons/7/71/Black.png"

	fmt.Println("parsed")

	http.HandleFunc("/", handleHome)
	http.HandleFunc("/search", handleSearch)
	http.HandleFunc("/filters", Filters)
	http.Handle("/style/", http.StripPrefix("/style/", http.FileServer(http.Dir("style"))))
	http.ListenAndServe(":8080", nil)
}

func parseAPI() {
	var data map[string]interface{}

	json.Unmarshal(fetchFile("https://groupietrackers.herokuapp.com/api"), &data)

	var artists []struct {
		ID           int      `json:"id"`
		Image        string   `json:"image"`
		Name         string   `json:"name"`
		Members      []string `json:"members"`
		CreationDate int      `json:"creationDate"`
		FirstAlbum   string   `json:"firstAlbum"`
	}

	json.Unmarshal(fetchFile(data["artists"].(string)), &artists)

	var concertData map[string]interface{}

	err := json.Unmarshal(fetchFile(data["relation"].(string)), &concertData)
	if err != nil {
		fmt.Println(err)
	}

	for i := 0; i < len(artists); i++ {
		concerts := concertData["index"].([]interface{})[i].(map[string]interface{})["datesLocations"].(map[string]interface{})
		var concertArray []concertlineup

		for location, dates := range concerts {
			var c concertlineup
			c.Location = strings.ReplaceAll(strings.ReplaceAll(location, "_", " "), "-", ", ")

			var dateArray []string
			for _, date := range dates.([]interface{}) {
				dateArray = append(dateArray, strings.ReplaceAll(date.(string), "-", "."))
			}
			c.Dates = dateArray
			concertArray = append(concertArray, c)
		}

		thing := group{
			ID:           i,
			Name:         artists[i].Name,
			Members:      artists[i].Members,
			FirstAlbum:   artists[i].FirstAlbum,
			CreationDate: strconv.Itoa(artists[i].CreationDate),
			Image:        artists[i].Image,
			Concerts:     concertArray,
		}
		groups = append(groups, thing)
	}

}

func fetchFile(url string) []byte {
	response, err := http.Get(url)
	if err != nil {
		fmt.Println("Error:", err)
		return nil
	}
	defer response.Body.Close()

	copied, err := io.ReadAll(response.Body)
	if err != nil {
		fmt.Println("Error:", err)
		return nil
	}

	return copied
}

func handleHome(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("index.html")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	data := struct {
		Groups   []group
		Shgroups []group
	}{
		Groups:   groups,
		Shgroups: groups,
	}

	if err := tmpl.Execute(w, data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func handleSearch(w http.ResponseWriter, r *http.Request) {
	text := r.FormValue("text")
	txt := strings.ToLower(text)
	if text == "" {
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}
	var shgroubs []group
	groupmap := make(map[string]bool)

	for _, group := range groups {
		if strings.Contains(strings.ToLower(group.Name), txt) && !groupmap[group.Name] {
			shgroubs = append(shgroubs, group)
			groupmap[group.Name] = true

		}

		for _, member := range group.Members {
			if strings.Contains(strings.ToLower(member), txt) && !groupmap[group.Name] {
				shgroubs = append(shgroubs, group)
				groupmap[group.Name] = true
				break
			}
		}

		if strings.Contains(strings.ToLower(group.FirstAlbum), txt) && !groupmap[group.Name] {
			shgroubs = append(shgroubs, group)
			groupmap[group.Name] = true
		}

		if strings.Contains(strings.ToLower(group.CreationDate), txt) && !groupmap[group.Name] {
			shgroubs = append(shgroubs, group)
			groupmap[group.Name] = true
		}

		for _, concert := range group.Concerts {
			if strings.Contains(strings.ToLower(concert.Location), txt) && !groupmap[group.Name] {
				shgroubs = append(shgroubs, group)
				groupmap[group.Name] = true
				break
			}
		}
	}

	tmpl, err := template.ParseFiles("index.html")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	data := struct {
		Groups   []group
		Shgroups []group
	}{
		Groups:   groups,
		Shgroups: shgroubs,
	}
	if err := tmpl.Execute(w, data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}
func Filters(w http.ResponseWriter, r *http.Request) {
	cdatefrom, _ := strconv.Atoi(r.FormValue("creation-date1"))
	cdateto, _ := strconv.Atoi(r.FormValue("creation-date2"))
	albumfrom, _ := strconv.Atoi(r.FormValue("first-album1"))
	albumto, _ := strconv.Atoi(r.FormValue("first-album2"))
	locationf := r.FormValue("location-filter")
	numberOFmembers := r.Form["fmembers"]
	var numMemArr []int
	for _, z := range numberOFmembers {
		val, _ := strconv.Atoi(z)
		numMemArr = append(numMemArr, val)
	}
	var filgroups []group
	for _, group := range groups {
		var found1 bool
		var found2 bool
		var found3 bool
		var found4 bool
		cdate, _ := strconv.Atoi(group.CreationDate)
		yearalbum := group.FirstAlbum[6:]
		albumdate, _ := strconv.Atoi(yearalbum)
		if cdate >= cdatefrom && cdate <= cdateto {
			found1 = true
		}
		if albumdate >= albumfrom && albumdate <= albumto {
			found2 = true
		}
		for _, concert := range group.Concerts {
			if concert.Location == locationf {
				found3 = true
				break
			}
		}
		if locationf == "" {
			found3 = true
		}
		if len(numberOFmembers) > 0 {
			for _, mem := range numMemArr {
				if len(group.Members) == mem {
					found4 = true
					break
				}
			}
		}
		if len(numberOFmembers) == 0 {
			found4 = true
		}
		if found1 && found2 && found3 && found4 {
			filgroups = append(filgroups, group)
		}
	}
	tmpl, err := template.ParseFiles("index.html")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	data := struct {
		Groups   []group
		Shgroups []group
	}{
		Groups:   groups,
		Shgroups: filgroups,
	}
	if err := tmpl.Execute(w, data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

}
