package css

import (
    "io/ioutil"
    "strings"
    "testing"
)

func TestCSSMediaQueries(t *testing.T) {
    // Read CSS file
    css, err := ioutil.ReadFile("style.css")
    if err != nil {
        t.Skip("CSS file not found, skipping test")
    }

    cssContent := string(css)

    // Check for responsive design
    expectedQueries := []string{
        "@media",
        "max-width: 768px",
        "grid-template-columns",
    }

    for _, query := range expectedQueries {
        if !strings.Contains(cssContent, query) {
            t.Errorf("CSS missing expected media query or property: %q", query)
        }
    }
}

func TestCSSClasses(t *testing.T) {
    css, err := ioutil.ReadFile("style.css")
    if err != nil {
        t.Skip("CSS file not found, skipping test")
    }

    cssContent := string(css)

    // Check for required CSS classes from templates
    expectedClasses := []string{
        ".artist-grid",
        ".artist-card",
        ".artist-image",
        ".artist-info",
        ".details-link",
        ".error-page",
        ".home-button",
    }

    for _, class := range expectedClasses {
        if !strings.Contains(cssContent, class) {
            t.Errorf("CSS missing expected class: %q", class)
        }
    }
}