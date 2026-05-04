package main

import (
	"fmt"
	"testing"
	"time"

	"github.com/tebeka/selenium"
)

const (
	port      = 4444
	targetURL = "https://www.selenium.dev/selenium/web/web-form.html"
)

func setupWebDriver(t *testing.T) selenium.WebDriver {
	caps := selenium.Capabilities{"browserName": "chrome"}
	chromeCaps := map[string][]string{
		"args": {
			"--headless",
			"--no-sandbox",
			"--disable-dev-shm-usage",
		},
	}
	caps["goog:chromeOptions"] = chromeCaps

	wd, err := selenium.NewRemote(caps, fmt.Sprintf("http://localhost:%d", port))
	if err != nil {
		t.Fatalf("Error connecting to WebDriver. Make sure chromedriver is running: %v", err)
	}

	wd.SetImplicitWaitTimeout(5 * time.Second)
	return wd
}

func TestSubmitForm(t *testing.T) {
	wd := setupWebDriver(t)
	defer wd.Quit()

	wd.Get(targetURL)

	textInput, err := wd.FindElement(selenium.ByID, "my-text-id")
	if err != nil {
		t.Fatal(err)
	}
	textInput.SendKeys("Hello, Selenium!")

	passwordInput, err := wd.FindElement(selenium.ByName, "my-password")
	if err != nil {
		t.Fatal(err)
	}
	passwordInput.SendKeys("SecretPassword123")

	submitBtn, err := wd.FindElement(selenium.ByCSSSelector, "button[type='submit']")
	if err != nil {
		t.Fatal(err)
	}
	submitBtn.Click()

	err = wd.WaitWithTimeout(func(wd selenium.WebDriver) (bool, error) {
		messageElem, _ := wd.FindElement(selenium.ByID, "message")
		if messageElem != nil {
			text, _ := messageElem.Text()
			return text == "Received!", nil
		}
		return false, nil
	}, 5*time.Second)

	if err != nil {
		t.Errorf("Form wasn't submitted successfully. Expected message 'Received!'")
	}
}

func TestCheckboxAndRadio(t *testing.T) {
	wd := setupWebDriver(t)
	defer wd.Quit()

	wd.Get(targetURL)

	check2, err := wd.FindElement(selenium.ByID, "my-check-2")
	if err != nil {
		t.Fatal(err)
	}
	check2.Click()

	radio2, err := wd.FindElement(selenium.ByID, "my-radio-2")
	if err != nil {
		t.Fatal(err)
	}
	radio2.Click()

	isCheck2Selected, _ := check2.IsSelected()
	if !isCheck2Selected {
		t.Errorf("Checkbox 2 should be selected after clicking	")
	}

	isRadio2Selected, _ := radio2.IsSelected()
	if !isRadio2Selected {
		t.Errorf("Radio button 2 should be selected after clicking")
	}
}

func TestDropdownAndTextarea(t *testing.T) {
	wd := setupWebDriver(t)
	defer wd.Quit()

	wd.Get(targetURL)

	selectElem, err := wd.FindElement(selenium.ByCSSSelector, "select[name='my-select']")
	if err != nil {
		t.Fatalf("Error finding dropdown: %v", err)
	}
	selectElem.Click()

	optionToSelect, err := wd.FindElement(selenium.ByCSSSelector, "option[value='2']")
	if err != nil {
		t.Fatalf("Error finding option: %v", err)
	}
	optionToSelect.Click()

	textarea, err := wd.FindElement(selenium.ByCSSSelector, "textarea[name='my-textarea']")
	if err != nil {
		t.Fatalf("Error finding textarea: %v", err)
	}
	expectedText := "This is a test message"
	textarea.SendKeys(expectedText)

	isOptionSelected, _ := optionToSelect.IsSelected()
	if !isOptionSelected {
		t.Errorf("Option 'Two' should be selected after clicking")
	}

	val, err := wd.ExecuteScript("return arguments[0].value;", []interface{}{textarea})
	if err != nil {
		t.Fatalf("Error executing JavaScript: %v", err)
	}

	textareaValue := val.(string)
	if textareaValue != expectedText {
		t.Errorf("Expected text: %s, but got: %s", expectedText, textareaValue)
	}
}
