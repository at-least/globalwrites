module example.com/main

go 1.27

require (
	example.com/dep v0.0.0
	example.com/main/nested v0.0.0
)

replace example.com/dep => ../dep

replace example.com/main/nested => ./nested
