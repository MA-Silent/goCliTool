package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strconv"
)

type Bug struct {
	Title string `json:"title"`
	Description string `json:"desc"`
	Priority string `json:"priority"`
	Status string `json:"status"`
}

func main(){
	title := flag.String("title","none","A title for the bug")
	desc := flag.String("desc","none","the Bugs description")
	priority := flag.String("priority","low","Low, Medium, High")
	list := flag.Bool("list", false, "to List or not to List")
	help := flag.Bool("help", false, "Help message")
	flag.Parse()
	if(*help){helpMessage();return}
	bug := Bug{Title: *title, Description: *desc, Priority: *priority, Status: "open"}

	bugArray := make([]Bug, 0, 5)
	copyJson(&bugArray);

	if(*list){
		fmt.Printf("There are %s bugs: \n", strconv.Itoa(len(bugArray)))
		for _,bug := range bugArray {
			fmt.Printf("%s: %s\n",bug.Title, bug.Description)
		}
		return;
	}

	if(bug.Title != "none" && bug.Title != "" && bug.Description != "none" && bug.Description != ""){
		bugArray = append(bugArray, bug)
	}else{
		helpMessage();
	}

	bugJson,err := json.MarshalIndent(bugArray, "", "  ")

	if(err != nil){return}
	os.WriteFile("bugs.json", bugJson, 0644)
}

func copyJson(bugArray *[]Bug){
	jsonData := make([]Bug, 0, 5)
	fileData, e := os.ReadFile("bugs.json")
	err := json.Unmarshal(fileData, &jsonData)
	if(e != nil || err != nil){return}

	var filtered []Bug
	for _, bug := range jsonData {
		if bug.Title != "" {
			filtered = append(filtered, bug)
		}
	}

	*bugArray = append(*bugArray, filtered...)
}

func helpMessage(){
	fmt.Printf("Usage: \n -list list all available bugs \n -title 'Here goes a title' \n -desc 'Here a description' \n -priority 'defaults to Low' to make a bug\n")
}
