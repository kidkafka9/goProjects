package main

import (
	"encoding/json/v2"
	"fmt"
	"os"
)

func main() {
	list := PodList{}
	err := json.UnmarshalRead(os.Stdin, &list)
	if err != nil {
		fmt.Fprintln(os.Stderr, "decode stdin:", err)
		os.Exit(1)
	}

	for _, pod := range list.Items {
		kills := findOOMKills(pod)

		for _, kill := range kills {
			fmt.Printf("%s/%s %s\n", kill.Namespace, kill.Pod, kill.Container)
		}
	}
}
