package banner

const art = `
   _   _ ___ _   _ _ __ _ __
  | | | / __| | | | '__| '_ \
  | |_| \__ \ |_| | |  | |_) |
   \__,_|___/\__,_|_|  | .__/
                       |_|
`

func Render(version string, color bool) string {
	tag := "        github.com/fecailabs  v" + version
	if color {
		return "\x1b[36m" + art + "\x1b[0m\x1b[90m" + tag + "\x1b[0m\n"
	}
	return art + tag + "\n"
}
