package images

const (
	maximumColumns     = 100
	maximumRows        = 40
	pixelsPerColumn    = 10
	cellsHeightToWidth = 2
	horizontalMargin   = 4
)

func cellSize(pixelWidth, pixelHeight, requestedWidth, availableWidth int) (columns, rows int) {
	displayed := pixelWidth
	if requestedWidth > 0 {
		displayed = requestedWidth
	}
	columns = max(1, min(displayed/pixelsPerColumn, availableWidth-horizontalMargin, maximumColumns))
	rows = heightInRows(columns, pixelWidth, pixelHeight)
	if rows > maximumRows {
		columns = max(1, maximumRows*cellsHeightToWidth*pixelWidth/pixelHeight)
		rows = min(heightInRows(columns, pixelWidth, pixelHeight), maximumRows)
	}
	return columns, rows
}

func heightInRows(columns, pixelWidth, pixelHeight int) int {
	divisor := pixelWidth * cellsHeightToWidth
	return max(1, (columns*pixelHeight+divisor-1)/divisor)
}
