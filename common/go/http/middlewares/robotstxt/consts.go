package robotstxt

var (
	// RobotsAllowAll contains robots.txt allows index on the site
	RobotsAllowAll = []byte("User-agent: *\nAllow: /")

	// RobotsDenyAll contains robots.txt denies index on the site
	RobotsDenyAll = []byte("User-agent: *\nDisallow: /")
)
