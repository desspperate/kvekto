package kvekto

type Server struct {
	cmds *Commands
}

func NewServer(c *Commands) Server {
	return Server{
		cmds: c,
	}
}
