module maigalaksija

go 1.24

require (
	github.com/mtrisic/vremeplov/core v0.0.0
	github.com/mtrisic/vremeplov/roms v0.0.0
)

require github.com/mtrisic/gozilog v1.1.1 // indirect

replace github.com/mtrisic/vremeplov/core => ./core

replace github.com/mtrisic/vremeplov/roms => ./roms

