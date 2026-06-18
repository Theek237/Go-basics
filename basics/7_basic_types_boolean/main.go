package main

import "fmt"

func main() {
	isLogged := true
	isAdmin := false
	hasSubscription := true

	canOpenDashboard := isLogged && hasSubscription

	canDeletPost := isAdmin || (isLogged && hasSubscription)

	fmt.Println("Can open dashboard? ", canOpenDashboard)
	fmt.Println("Can delete post? ", canDeletPost)
}
