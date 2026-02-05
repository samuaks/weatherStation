package main

import (
	"bufio"
	f "fmt"
	"os"
	"strings"
	conv"strconv"
)

type Sensor struct {
	id    int
	name  string
	value float32
	null  bool
}

func (s *Sensor) setValue(f float32) {
	s.null = false
	s.value = f
}

func (s *Sensor) setNullValue() {
	s.null = true
	s.value = 0
}

func (s *Sensor) format() string {
	if s.null {
		return f.Sprintf("%s:NULL", s.name)
	} else {
		return f.Sprintf("%s:%g", s.name, s.value)
	}
}

func clear(data []Sensor) {
	for i := range data {
		ptr := &data[i]
		ptr.value = 0
		ptr.null = true
	}
}

func updateById(data []Sensor, id int, value float32, unknown bool) {
	for i := range data {
		ptr := &data[i]
		if id == ptr.id {
			if !unknown {
				ptr.setValue(value)
			} else {
				ptr.setNullValue()
			}
		}
	}
}

func printAll(data []Sensor) {
	for _, d := range data {
		f.Println(d.format())
	}
}

func main() {
	f.Println(SYSTEM_STANDARD_GREETING)
	data := []Sensor{
		{1, "airTemp", 0, true},
		{2, "airPressure", 0, true},
		{7, "precipitation", 0, true},
		{11, "windSpeed", 0, true},
		{12, "windDirection", 0, true},
		{13, "humidity", 0, true},
		{14, "dewPoint", 0, true},
		{15, "soilMoisture", 0, true},
		{22, "cloudCover", 0, true},
	}
	scanner := bufio.NewScanner(os.Stdin)

	for scanner.Scan() {
		text := scanner.Text()
		trimmed := strings.TrimSpace(text)

		switch trimmed {
			case "get":
				 	printAll(data)
			case "clear":
					clear(data)
			case "exit":
				f.Println("Exiting...")
				return
			default:
				id,value, unknown := InputParser(trimmed)
				updateById(data, id, value, unknown)



		}
	}
}

func InputParser(s string) (id int, value float32, unknown bool) {
	before, after, _ := strings.Cut(s, ",")
	i, erri := conv.ParseInt(before, 10, 32)

	if erri != nil {
		return 0,0,false
	}

	if after == "NULL" {
		return int(i), 0, true
	}

	f, errf := conv.ParseFloat(after, 32)

	if errf != nil {
		return 0,0,false
	}
	return int(i), float32(f), false

}
