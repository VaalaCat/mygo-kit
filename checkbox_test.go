package kit

import (
	"github.com/VaalaCat/mygo/ui"
	"testing"
)

// TestCheckbox 验证选择框的公开交互。
func TestCheckbox(t *testing.T) {
	// 1. 使用真实离屏输入逐项驱动公开组件。
	tests := []struct {
		name string
		run  func(*testing.T)
	}{
		{"checkbox", func(t *testing.T) {
			on := ui.NewSignal(false)
			tt := ui.NewTester(func() { ApplyTheme(OneDark()); Checkbox(on, "Enable") }, 300, 120)
			tt.Click("Enable")
			if !on.Peek() {
				t.Fatal("not checked")
			}
			tt.Key(0, ui.KeySpace)
			if on.Peek() {
				t.Fatal("Space did not toggle")
			}
		}},
	}
	for _, test := range tests {
		t.Run(test.name, test.run)
	}
}

// TestCheckboxDisabled 验证已有焦点或展开状态的选择框禁用后不再修改值。
func TestCheckboxDisabled(t *testing.T) {
	// 1. 先建立交互状态，再用下一帧禁用，最后发送输入。
	tests := []struct {
		name string
		run  func(*testing.T)
	}{
		{"checkbox", func(t *testing.T) {
			on := ui.NewSignal(false)
			disabled := ui.NewSignal(false)
			changes := 0
			tt := ui.NewTester(func() {
				ApplyTheme(OneLight())

				Checkbox(on, "Check").Disabled(disabled).OnChange(func() { changes++ })
			}, 400, 200)
			tt.Click("Check")
			if !on.Peek() {
				t.Fatal("setup")
			}
			disabled.Set(true)
			tt.Frame()
			before := changes
			tt.Key(0, ui.KeySpace)
			tt.Click("Check")
			if !on.Peek() || changes != before {
				t.Fatalf("disabled change: value=%v changes=%d before=%d", on, changes, before)
			}
		}},
	}
	for _, test := range tests {
		t.Run(test.name, test.run)
	}
}
