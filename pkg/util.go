package util

import (
	"fmt"
	"net"
	"reflect"
	"strings"

	"github.com/sujalshah-bit/share/internal/config"
)

// GetLANIP returns the first non-loopback IPv4 address
func GetLANIP() (string, error) {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return "", err
	}

	for _, addr := range addrs {
		// Check if it's an IP network
		if ipNet, ok := addr.(*net.IPNet); ok && !ipNet.IP.IsLoopback() {
			if ipNet.IP.To4() != nil && !isLinkLocal(ipNet.IP) {
				return ipNet.IP.String(), nil
			}
		}
	}
	return "", fmt.Errorf("no LAN IP address found")
}

func isLinkLocal(ip net.IP) bool {
	if ip4 := ip.To4(); ip4 != nil {
		return ip4[0] == 169 && ip4[1] == 254
	}
	return false
}

// Color constants for terminal output
const (
	ColorReset  = "\033[0m"
	ColorRed    = "\033[31m"
	ColorGreen  = "\033[32m"
	ColorYellow = "\033[33m"
	ColorBlue   = "\033[34m"
	ColorPurple = "\033[35m"
	ColorCyan   = "\033[36m"
	ColorGray   = "\033[90m"
)

// PrintConfig prints the config object recursively with proper formatting
func PrintConfig(config *config.Config) {
	fmt.Printf("%sCONFIGURATION%s\n", ColorCyan, ColorReset)
	fmt.Println(strings.Repeat("=", 50))

	if config == nil {
		fmt.Printf("%s<nil>%s\n", ColorRed, ColorReset)
		return
	}

	printStruct(reflect.ValueOf(config).Elem(), "", 0)
	fmt.Println()
}

// Helper function to print any struct recursively
func printStruct(v reflect.Value, prefix string, depth int) {
	if !v.IsValid() {
		fmt.Printf("%s%s<nil>%s\n", prefix, ColorRed, ColorReset)
		return
	}

	// Handle nil pointers
	if v.Kind() == reflect.Ptr {
		if v.IsNil() {
			fmt.Printf("%s%s<nil>%s\n", prefix, ColorGray, ColorReset)
			return
		}
		v = v.Elem()
	}

	// Handle different types
	switch v.Kind() {
	case reflect.Struct:
		printStructFields(v, prefix, depth)
	case reflect.Slice, reflect.Array:
		printSlice(v, prefix, depth)
	case reflect.Map:
		printMap(v, prefix, depth)
	case reflect.String:
		fmt.Printf("%s\"%s%s%s\"%s\n", prefix, ColorGreen, v.String(), ColorGreen, ColorReset)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		fmt.Printf("%s%s%d%s\n", prefix, ColorYellow, v.Int(), ColorReset)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		fmt.Printf("%s%s%d%s\n", prefix, ColorYellow, v.Uint(), ColorReset)
	case reflect.Bool:
		fmt.Printf("%s%s%v%s\n", prefix, ColorPurple, v.Bool(), ColorReset)
	default:
		fmt.Printf("%s%v\n", prefix, v.Interface())
	}
}

// Print struct fields
func printStructFields(v reflect.Value, prefix string, depth int) {
	t := v.Type()

	for i := 0; i < v.NumField(); i++ {
		field := t.Field(i)
		fieldValue := v.Field(i)

		// Skip empty slices/maps if they have omitempty tag
		if shouldSkipField(field, fieldValue) {
			continue
		}

		// Get field name from YAML tag or use struct field name
		fieldName := getFieldName(field)

		// Print field name with indentation
		indent := getIndent(depth)
		fieldPrefix := fmt.Sprintf("%s%s%s: ", indent, ColorBlue, fieldName)

		fmt.Printf("%s%s", prefix, fieldPrefix)

		// Print the value
		printStruct(fieldValue, "", depth+1)
	}
}

// Print slices/arrays
func printSlice(v reflect.Value, prefix string, depth int) {
	if v.Len() == 0 {
		fmt.Printf("%s[]\n", prefix)
		return
	}

	fmt.Println("[")

	for i := 0; i < v.Len(); i++ {
		indent := getIndent(depth + 1)
		elemPrefix := fmt.Sprintf("%s%s- ", indent, ColorPurple)

		// For simple types, print inline
		elem := v.Index(i)
		if isSimpleType(elem.Kind()) {
			fmt.Printf("%s%s", prefix, elemPrefix)
			printStruct(elem, "", depth+2)
		} else {
			// For complex types, print on new line
			fmt.Printf("%s%s\n", prefix, elemPrefix)
			printStruct(elem, getIndent(depth+2), depth+2)
		}
	}

	fmt.Printf("%s%s]%s\n", prefix, getIndent(depth), ColorReset)
}

// Print maps (though not used in your structs, included for completeness)
func printMap(v reflect.Value, prefix string, depth int) {
	if v.Len() == 0 {
		fmt.Printf("%s{}\n", prefix)
		return
	}

	fmt.Println("{")

	keys := v.MapKeys()
	for _, key := range keys {
		indent := getIndent(depth + 1)
		value := v.MapIndex(key)

		fmt.Printf("%s%s%s: ", prefix, indent, key)
		printStruct(value, "", depth+1)
	}

	fmt.Printf("%s%s}%s\n", prefix, getIndent(depth), ColorReset)
}

// Helper functions
func getIndent(depth int) string {
	return strings.Repeat("  ", depth)
}

func getFieldName(field reflect.StructField) string {
	// Try to get name from YAML tag
	yamlTag := field.Tag.Get("yaml")
	if yamlTag != "" {
		// Remove any options like "omitempty"
		if commaIdx := strings.Index(yamlTag, ","); commaIdx != -1 {
			return yamlTag[:commaIdx]
		}
		return yamlTag
	}

	// Fall back to struct field name
	return field.Name
}

func shouldSkipField(field reflect.StructField, value reflect.Value) bool {
	// Check if field has omitempty tag and is zero value
	yamlTag := field.Tag.Get("yaml")
	if strings.Contains(yamlTag, "omitempty") {
		return value.IsZero()
	}
	return false
}

func isSimpleType(kind reflect.Kind) bool {
	simpleKinds := []reflect.Kind{
		reflect.Bool,
		reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64,
		reflect.String,
	}

	for _, k := range simpleKinds {
		if kind == k {
			return true
		}
	}
	return false
}

// Alternative simplified version without colors (for non-TTY environments)
func PrintConfigSimple(config *config.Config) {
	fmt.Println("CONFIGURATION")
	fmt.Println(strings.Repeat("=", 50))

	if config == nil {
		fmt.Println("<nil>")
		return
	}

	printStructSimple(reflect.ValueOf(config).Elem(), "", 0)
	fmt.Println()
}

func printStructSimple(v reflect.Value, prefix string, depth int) {
	if !v.IsValid() {
		fmt.Printf("%s<nil>\n", prefix)
		return
	}

	if v.Kind() == reflect.Ptr {
		if v.IsNil() {
			fmt.Printf("%s<nil>\n", prefix)
			return
		}
		v = v.Elem()
	}

	switch v.Kind() {
	case reflect.Struct:
		t := v.Type()
		for i := 0; i < v.NumField(); i++ {
			field := t.Field(i)
			fieldValue := v.Field(i)

			if shouldSkipField(field, fieldValue) {
				continue
			}

			fieldName := getFieldName(field)
			indent := getIndent(depth)

			fmt.Printf("%s%s: ", indent, fieldName)
			printStructSimple(fieldValue, "", depth+1)
		}

	case reflect.Slice, reflect.Array:
		if v.Len() == 0 {
			fmt.Println("[]")
			return
		}

		fmt.Println("[")
		for i := 0; i < v.Len(); i++ {
			indent := getIndent(depth + 1)
			fmt.Printf("%s- ", indent)
			printStructSimple(v.Index(i), "", depth+2)
		}
		fmt.Printf("%s]\n", getIndent(depth))

	case reflect.String:
		fmt.Printf("\"%v\"\n", v.String())

	default:
		fmt.Printf("%v\n", v.Interface())
	}
}

// Example usage function
func main() {
	// Create a sample config
	config := &config.Config{
		Sender: &config.Sender{
			Paths: config.Paths{
				Files: []config.Resource{
					{ID: 20, Path: "/Users/sujalshah/Desktop/code/projects/wow.js"},
					{ID: 21, Path: "/Users/sujalshah/Desktop/code/projects/test.go"},
				},
				Folder: []config.Resource{
					{ID: 1343, Path: "/Users/sujalshah/Desktop/code/projects/"},
				},
			},
		},
		Receiver: &config.ReceiverConfig{
			PeerAddr: []config.PeerAddr{
				{
					Addr:               "localhost:8080",
					RequestedResources: []int{8, 9, 101, 23},
					SaveDir:            "./downloads",
				},
				{
					Addr:               "127.0.0.1:8081",
					RequestedResources: []int{1, 2, 3, 4},
					SaveDir:            "./downloads",
				},
			},
		},
	}

	// Print with colors
	fmt.Println("=== COLORED OUTPUT ===")
	PrintConfig(config)

	// Print without colors
	fmt.Println("\n=== SIMPLE OUTPUT ===")
	PrintConfigSimple(config)

	// Test with nil config
	fmt.Println("\n=== NIL CONFIG TEST ===")
	PrintConfig(nil)

	// Test with empty config
	fmt.Println("\n=== EMPTY CONFIG TEST ===")
	// PrintConfig(&config.Config{})
}
