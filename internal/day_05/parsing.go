package day_05

import (
	"regexp"
	"strconv"
)

func parseLines(line string) []Button {
	re := regexp.MustCompile(`\[(?P<append>\d)]|\[(?P<bksp>bksp)]|\[(?P<oct>oct)]|\[(?P<replace>(?P<from>\d)->(?P<to>\d))]|\[\*(?P<mult>\d)]|\[/(?P<div>\d)]`)
	matches := re.FindAllStringSubmatch(line, -1)
	names := re.SubexpNames()

	var buttons []Button

	for _, match := range matches {
		matchMap := make(map[string]string)
		for i, name := range names {
			matchMap[name] = match[i]
		}
		if matchMap["append"] != "" {
			value, err := strconv.ParseInt(matchMap["append"], 10, 64)
			if err != nil {
				panic(err)
			}
			buttons = append(buttons, &AppendButton{value: value})
			continue
		}
		if matchMap["mult"] != "" {
			value, err := strconv.ParseInt(matchMap["mult"], 10, 64)
			if err != nil {
				panic(err)
			}
			buttons = append(buttons, &MultiplyButton{value: value})
			continue
		}
		if matchMap["div"] != "" {
			value, err := strconv.ParseInt(matchMap["div"], 10, 64)
			if err != nil {
				panic(err)
			}
			buttons = append(buttons, &DivideButton{value: value})
			continue
		}
		if matchMap["bksp"] != "" {
			buttons = append(buttons, &BackspaceButton{})
			continue
		}
		if matchMap["oct"] != "" {
			buttons = append(buttons, &OctalButton{})
			continue
		}
		if matchMap["replace"] != "" {
			from := matchMap["from"]
			to := matchMap["to"]
			buttons = append(buttons, &ReplaceButton{from: from, to: to})
			continue
		}
	}

	return buttons
}
