.PHONY: day run regen

# Scaffold the next day (or a specific one with DAY=n) and register it.
day:
	@go run ./tools/newday $(if $(DAY),-day $(DAY))

# Run a day: `make run` runs the latest, `make run DAY=3` runs day 3.
run:
	@go run . $(if $(DAY),-day $(DAY))

# Rebuild days.go from the directories under days/.
regen:
	@go run ./tools/newday -regen
