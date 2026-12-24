package scenraview

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo-scenra/flowproject"
)

// The catalogs' language is matched to the one shown as NSGo matches an
// app's, and a message missing in it falls back to the text, then the
// source.
func TestTextsSayTheirMessagesInTheLanguageShown(t *testing.T) {
	dir := folderOfFiles(t, map[string]string{
		"locales/en.yaml":      "hi: Hello\nbye: Bye\nonly: Only English\n",
		"locales/zh-Hans.yaml": "hi: 你好\nbye: 再见\n",
		"locales/de.yaml":      "hi: Hallo\n",
	})
	pics := flowproject.Disk.Scan(dir, nil).Assets
	for _, c := range []struct{ shown, key, text, want string }{
		{"en", "hi", "", "Hello"},
		{"en-GB", "hi", "", "Hello"},
		{"zh-Hans", "hi", "", "你好"},
		{"zh-CN", "bye", "", "再见"},
		{"de-CH", "hi", "", "Hallo"},
		{"de", "bye", "Tschüss", "Tschüss"},
		{"de", "bye", "", "Bye"},
		{"ja", "hi", "", "Hello"},
		{"zh-Hans", "gone", "", "gone"},
	} {
		if got := say(pics, c.shown, c.key, c.text); got != c.want {
			t.Errorf("say(%q, %q, %q) = %q, want %q", c.shown, c.key, c.text, got, c.want)
		}
	}
	if got := say(flowproject.Assets{}, "en", "hi", "Hi"); got != "Hi" {
		t.Fatalf("without catalogs says %q", got)
	}
}

func TestDesignsShowTheMessagesOfTheCatalogs(t *testing.T) {
	dir := folderOfFiles(t, map[string]string{
		"home.scenra":            "design\ntext key=hi\nuse card\nuse card title=Mocha\n",
		"components/card.scenra": "component\ntext Latte name=title key=latte\n",
		"locales/en.yaml":        "hi: Hello\nlatte: Latte macchiato\n",
	})
	app, e := startEditor(t)
	openPath(t, app, e, filepath.Join(dir, "home.scenra"))
	app.WaitFor("design >> text:Hello", 5*time.Second)
	app.Find("design >> text:Latte macchiato")
	app.Find("design >> text:Mocha")
	// Changing a catalog redraws the designs showing its messages.
	os.WriteFile(filepath.Join(dir, "locales", "en.yaml"), []byte("hi: Hello there\nlatte: Latte macchiato\n"), 0o644)
	app.WaitFor("design >> text:Hello there", 5*time.Second)
}

// A file's key names it by a message, group and all, so its name follows
// the language shown as its texts do.
func TestFilesShowTheNamesTheirKeysGive(t *testing.T) {
	dir := folderOfFiles(t, map[string]string{
		"orders.scenra":          "design key=orders name=Orders\ntext \"Orders\"\n",
		"flows/pay.scenra":       "flow key=pay\nnode a \"Pay\"\n",
		"components/back.scenra": "component key=back\ntext \"Back\"\n",
		"locales/en.yaml":        "orders: Shop/All orders\npay: Pay now\nback: Phone/Back button\n",
		"locales/zh-Hans.yaml":   "orders: 商店/订单\npay: 付款\nback: 手机/返回按钮\n",
	})
	pics := flowproject.Disk.Scan(dir, nil).Assets
	got := localized([]flowproject.Entry{{Path: "back.scenra", Key: "back"}, {Path: "home.scenra", Name: "Home"}}, pics, "zh-CN")
	if got[0].Title() != "手机/返回按钮" || got[1].Title() != "Home" {
		t.Fatalf("named %q and %q", got[0].Title(), got[1].Title())
	}
	app, e := startEditor(t)
	openPath(t, app, e, dir)
	app.WaitFor("id:group-Shop >> label:All orders", 5*time.Second)
	app.Press("id:group-Shop >> label:All orders")
	app.WaitFor("id:design", time.Second)
	if got := shownName(app); got != "Shop/All orders" {
		t.Fatalf("the header names the file %q", got)
	}
	app.Press("id:tab-flows")
	app.WaitFor("id:files >> label:Pay now", time.Second)
	app.Post(e.ShowComponents)
	app.WaitFor("id:showcase-group-Phone", time.Second)
	app.Find("id:showcase >> text:Back button")
}

func TestDesignToolbarSwitchesDesignLocale(t *testing.T) {
	dir := folderOfFiles(t, map[string]string{
		"home.scenra":            "design a key=homeTitle\ntext key=hi\n\ndesign b key=detailTitle\ntext key=bye\n",
		"components/card.scenra": "component key=cardName\ntext key=hi\n",
		"locales/en.yaml":        "homeTitle: Home\ndetailTitle: Detail\ncardName: Card\nhi: Hello\nbye: Bye\n",
		"locales/zh-Hans.yaml":   "homeTitle: 首页\ndetailTitle: 详情\ncardName: 卡片\nhi: 你好\nbye: 再见\n",
	})
	app, e := startEditor(t)
	openPath(t, app, e, filepath.Join(dir, "home.scenra"))
	app.WaitFor("design >> text:Hello", 5*time.Second)

	// Defaults to following the app language.
	if got := e.DesignLocale(); got != "" {
		t.Fatalf("default DesignLocale = %q, want empty (follow app)", got)
	}
	app.Find("design >> text:Home")

	// Switch to Simplified Chinese from the design toolbar.
	app.Press("id:design-locale")
	app.WaitFor("id:design-locale-zh-Hans", time.Second)
	app.Find("id:design-locale-app")
	app.Press("id:design-locale-zh-Hans")
	app.WaitFor("design >> text:你好", 5*time.Second)
	app.Find("design >> text:首页")
	if got := e.DesignLocale(); got != "zh-Hans" {
		t.Fatalf("DesignLocale after pick = %q, want zh-Hans", got)
	}

	// The showcase canvas honors the same locale and exposes its own switcher.
	app.Post(e.ShowComponents)
	app.WaitFor("id:showcase >> text:你好", 5*time.Second)
	app.Find("id:showcase >> text:卡片")
	app.Press("id:showcase-locale")
	app.WaitFor("id:showcase-locale-app", time.Second)
	app.Press("id:showcase-locale-app")
	app.WaitFor("id:showcase >> text:Hello", 5*time.Second)
	if got := e.DesignLocale(); got != "" {
		t.Fatalf("DesignLocale after follow app = %q, want empty", got)
	}

	// Without locale catalogs the language button stays hidden.
	bare := folderOfFiles(t, map[string]string{
		"home.scenra": "design\ntext \"Only\"\n",
	})
	openPath(t, app, e, filepath.Join(bare, "home.scenra"))
	app.WaitFor("design >> text:Only", 5*time.Second)
	app.WaitForGone("id:design-locale", time.Second)
}
