.PHONY: check lint

check: lint
?check 	shellcheck scripts/*.sh site/profile/files/backup/*.sh

lint:
	puppet-lint --fail-on-warnings manifests site
