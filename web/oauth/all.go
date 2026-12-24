package oauth

import (
	_ "github.com/byethan/komari/web/oauth/factory"
	_ "github.com/byethan/komari/web/oauth/generic"
	_ "github.com/byethan/komari/web/oauth/github"
)

func All() {
	//empty function to ensure all OIDC providers are registered
}
