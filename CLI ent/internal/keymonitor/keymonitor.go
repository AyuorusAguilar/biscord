package keymonitor

import (
	"strings"

	"github.com/moutend/go-hook/pkg/keyboard"
	"github.com/moutend/go-hook/pkg/types"
)

func KeyMon(channel chan string) error {
	keyboardChan := make(chan types.KeyboardEvent)
	if err := keyboard.Install(nil, keyboardChan); err != nil {
		return err
	}
	defer keyboard.Uninstall()

	for {
		k := <-keyboardChan
		if k.Message.String() == "WM_KEYDOWN" {
			if _, ok := validKeys[k.VKCode.String()]; !ok {
				continue
			}
			key := strings.TrimPrefix(k.VKCode.String(), "VK_")
			channel <- key
		}
	}
}

var validKeys = map[string]struct{}{
	"VK_A":        {},
	"VK_B":        {},
	"VK_C":        {},
	"VK_D":        {},
	"VK_E":        {},
	"VK_F":        {},
	"VK_G":        {},
	"VK_H":        {},
	"VK_I":        {},
	"VK_J":        {},
	"VK_K":        {},
	"VK_L":        {},
	"VK_M":        {},
	"VK_N":        {},
	"VK_O":        {},
	"VK_P":        {},
	"VK_Q":        {},
	"VK_R":        {},
	"VK_S":        {},
	"VK_T":        {},
	"VK_U":        {},
	"VK_V":        {},
	"VK_W":        {},
	"VK_1":        {},
	"VK_2":        {},
	"VK_3":        {},
	"VK_4":        {},
	"VK_5":        {},
	"VK_6":        {},
	"VK_7":        {},
	"VK_8":        {},
	"VK_9":        {},
	"VK_0":        {},
	"VK_LCONTROL": {},
	"VK_BACK":     {},
	"VK_RETURN":   {},
}
