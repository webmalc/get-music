package main

func main() {
	config := newConfig()
	repo := newRepo(config)
	manager := newManager(repo, config)
	handlers := newHandlers(config, manager)
	router := newRouter(handlers, config)
	router.run()
}
