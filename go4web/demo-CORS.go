package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"strconv"
	"strings"
)

type Course struct {
	ID    int    `json: "id"`
	Price int    `json: "price"`
	Name  string `json: "name"`
}

var CourseList []Course

func init() {
	courseJSON := `[{
		"id":1,
		"price":2590,
		"name":"Python"
	},
	{
		"id":2,
		"price":1500,
		"name":"Java"
	}
	]`

	err := json.Unmarshal([]byte(courseJSON), &CourseList)
	if err != nil {
		log.Fatal(err)
	}
}
func getNextID() int {
	higestID := -1
	for _, course := range CourseList {
		if higestID < course.ID {
			higestID = course.ID
		}

	}
	return higestID + 1
}
func couseHanderler(w http.ResponseWriter, r *http.Request) {
	urlPathSegment := strings.Split(r.URL.Path, "course/")
	ID, err := strconv.Atoi(urlPathSegment[len(urlPathSegment)-1])
	if err != nil {
		log.Print(err)
		w.WriteHeader(http.StatusNotFound)

	}
	course, listIndex := findID(ID)
	if course == nil {
		http.Error(w, fmt.Sprintf("no course with id %d", listIndex), http.StatusNotFound)
		return
	}
	switch r.Method {
	case http.MethodGet:
		courseJson, err := json.Marshal(course)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write(courseJson)
	case http.MethodPut:
		var updateCourse Course
		byteBody, err := ioutil.ReadAll(r.Body)
		if err != nil {

			w.WriteHeader(http.StatusBadRequest)
			return
		}
		err = json.Unmarshal(byteBody, &updateCourse)
		if err != nil {

			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if course.ID != ID {
			fmt.Println("bug :", updateCourse, course)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		course = &updateCourse //
		CourseList[listIndex] = *course
		w.WriteHeader(http.StatusOK)
		return
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

}
func findID(ID int) (*Course, int) {
	for i, course := range CourseList {
		if course.ID == ID {
			return &course, i
		}
	}
	return nil, 0
}

func cousesHanderler(w http.ResponseWriter, r *http.Request) {
	couseJSON, err := json.Marshal(CourseList)
	switch r.Method {
	case http.MethodGet:
		if err != nil {

			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write(couseJSON)
	case http.MethodPost:
		var newCourse Course
		Bodybyte, err := ioutil.ReadAll(r.Body)
		// fmt.Println(string(Bodybyte))
		if err != nil {

			w.WriteHeader(http.StatusBadRequest)
			return
		}
		err = json.Unmarshal(Bodybyte, &newCourse)
		if err != nil {
			// fmt.Println(err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		newCourse.ID = getNextID()
		CourseList = append(CourseList, newCourse)
		w.WriteHeader(http.StatusCreated)
		return
	}
}

// func middlewareHandler(handler http.Handler) http.Handler {
// 	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
// 		fmt.Println("begore hander middle start")

// 		handler.ServeHTTP(w, r)
// 		fmt.Println("begore hander middle finised")
// 	})
// }

// func enableCorsMiddleware(w http.ResponseWriter, r *http.Request) {

// }
func enableCorsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func main() {
	couseItemHandler := http.HandlerFunc(couseHanderler)
	couseListHandler := http.HandlerFunc(cousesHanderler)
	http.Handle("/course/", enableCorsMiddleware(couseItemHandler))
	http.Handle("/course", enableCorsMiddleware(couseListHandler))
	// http.Handle("/course/", middlewareHandler(couseItemHandler))
	// http.Handle("/course", middlewareHandler(couseListHandler))

	http.ListenAndServe(":5000", nil)
}
