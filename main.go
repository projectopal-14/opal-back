package main

func main() {
	db, err := initConnection("vaults.db")
	if err != nil {
		panic(err)
	}
	vault, err := DetachVault(db, "132d9f7d-4446-4d9a-b8d0-afe569bc1ae1")

	println(vault)

}
