package main

import (
	"flag"
	"fmt"
	"os"
)

// Launch the program and execute according to the supplied flag
func main() {

	helpme := flag.Bool("help", false, "Display help information")
	weekly := flag.Bool("release", false, "Display help information")
	version := flag.Bool("version", false, "Display help information")
	flag.Parse()

	if flag.NFlag() > 0 {
		switch {
		case *helpme:
			help()
		case *weekly:
			logo()
			credits()
			serialize()
			trout = compiler()
			proceed(trout)
			changedir()
			prepare()
			release = os.Args[2]
			packagist()
			journal("Branch " + branch + release + " for Production release " + release + " created.")
		case *version:
		default:
			inform("Arguments not recognized - ")
		}
	} else {
		alert("No arguments found - ")
	}
}

// Provide and highlight an informational message
func inform(message string) {
	Yellow.Printf("%s", "** ")
	fmt.Print(message)
	Yellow.Println(" **")
}

// Print a colourized error message
func alert(message string) {
	Red.Printf("\n%s", "Error: ")
	fmt.Printf("%s", message)
	BGRed.Println(halt)
	inform("Use -h to display help information")
	os.Exit(0)
}

// Print help information for using the program
func help() {
	Yellow.Println("\nUsage:")
	fmt.Println("  [program] [optional flag] [release name or number]")
	Yellow.Println("\n Flags:")
	Green.Printf("%s", "  -help")
	fmt.Println("		Help Information")
	Green.Printf("%s", "  -version")
	fmt.Println("	Display Program Version")
	Yellow.Println("\nExample:")
	fmt.Println("  From the folder containing your compiled executable, run:")
	Green.Printf("%s", "    trout 88")
	Yellow.Println("\nHelp:")
	fmt.Println("  For more information go to:")
	Green.Println("    https://github.com/farghul/trout.git")
}

// Print a colourized logo, indicating the program is running
func logo() {
	Green.Println("▗▄▄▄▖▗▄▄▖  ▗▄▖ ▗▖ ▗▖▗▄▄▄▖")
	Green.Println("  █  ▐▌ ▐▌▐▌ ▐▌▐▌ ▐▌  █  ")
	Green.Println("  █  ▐▛▀▚▖▐▌ ▐▌▐▌ ▐▌  █  ")
	Green.Println("  █  ▐▌ ▐▌▝▚▄▞▘▝▚▄▞▘  █  ")
	Green.Println(bv)
}

// Print the program mission statement and creator credit
func credits() {
	fmt.Println("\nA `Release to Production` install tool for WordPress plugins")
	fmt.Println("Created by Byron Stuike")
}
