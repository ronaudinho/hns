package hns

import (
	"context"
	"fmt"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// some naming could be better
type App struct {
	*tview.Application
	topics, list *tview.List
	inputField   *tview.InputField
	// current loaded topic contents
	current string
	// simple cache to save bandwidth
	// map topics and contents
	// TODO: replace with actual content instead of string
	contents map[string][]string
}

func NewApp() *App {
	contents := make(map[string][]string)
	topics := tview.NewList()
	list := tview.NewList()
	inputField := tview.NewInputField()

	return &App{
		Application: tview.NewApplication(),
		topics:      topics,
		list:        list,
		inputField:  inputField,
		contents:    contents,
	}
}

func (a *App) MainPage(ctx context.Context) error {
	a.inputField.SetLabel("+").
		SetFieldWidth(20).
		SetDoneFunc(func(key tcell.Key) {
			if key == tcell.KeyEnter {
				topic := a.inputField.GetText()
				if topic != "" {
					a.addTopic(topic)
					a.inputField.SetText("")
					// switch focus back to topics list after adding
					a.SetFocus(a.topics)
				}
			} else if key == tcell.KeyEscape {
				// switch focus back to topics on escape
				a.SetFocus(a.topics)
			}
		})

	add := tview.NewFlex().
		SetDirection(tview.FlexColumn).
		AddItem(a.inputField, 0, 3, false)

	// top section with topics list and add form
	top := tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(a.topics, 0, 1, true).
		AddItem(add, 1, 0, false)
	top.SetBorder(true).SetTitle("topics")

	a.list.SetBorder(true).SetTitle("contents")

	root := tview.NewFlex().
		SetDirection(tview.FlexColumn).
		AddItem(top, 0, 1, true).
		AddItem(a.list, 0, 1, false)

	// TODO: key bindings can be configured
	a.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyTab:
			current := a.GetFocus()
			switch current {
			case a.topics:
				a.SetFocus(a.list)
			case a.list:
				a.SetFocus(a.topics)
			default:
				a.SetFocus(a.topics)
			}
			return nil
		case tcell.KeyCtrlN:
			// shortcut to add new topic
			a.SetFocus(a.inputField)
			return nil
		case tcell.KeyCtrlR:
			// shortcut to refresh current topic
			a.RefreshCurrentTopic()
			return nil
		}
		return event
	})

	return a.Application.SetRoot(root, true).SetFocus(a.topics).Run()
}

func (a *App) addTopic(topic string) {
	// check if topic already exists
	// TODO: could maintain a list of topics for easier check
	for i := 0; i < a.topics.GetItemCount(); i++ {
		existingTopic, _ := a.topics.GetItemText(i)
		if existingTopic == topic {
			a.topics.SetCurrentItem(i)
			a.getContents(topic)
			return
		}
	}

	itemIndex := a.topics.GetItemCount()
	a.topics.AddItem(topic, "", rune('1'+itemIndex), func() {
		a.getContents(topic)
		// switch focus to content list when topic is selected
		a.SetFocus(a.list)
	})
}

func (a *App) getContents(topic string) {
	if a.current == topic {
		return
	}

	a.current = topic
	a.list.Clear()

	// update the list title to show current topic
	a.list.SetTitle(fmt.Sprintf("%s", topic))

	contents, ok := a.contents[topic]
	if !ok {
		a.downloadContents(topic)
		contents = a.contents[topic]
	}

	for i, content := range contents {
		a.list.AddItem(content, "", rune('a'+i), func() {
			// TODO: implement content viewing here
			// for now, just show a message
			selectedIndex := a.list.GetCurrentItem()
			if selectedIndex >= 0 && selectedIndex < len(contents) {
				a.list.SetTitle(topic)
			}
		})
	}

	if len(contents) > 0 {
		a.list.SetCurrentItem(0)
	}
}

func (a *App) downloadContents(topic string) {
	// TODO: mock implementation - replace with actual download logic
	var contents []string
	for i := 0; i < 5; i++ {
		contents = append(contents, fmt.Sprintf("%s - %d", topic, i))
	}
	a.contents[topic] = contents
}

// RefreshCurrentTopic forces a refresh of the current topic's contents
// does not currently work
func (a *App) RefreshCurrentTopic() {
	if a.current != "" {
		delete(a.contents, a.current)
		a.getContents(a.current)
	}
}
