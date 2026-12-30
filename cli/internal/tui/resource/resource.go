package resource

type Section int

const (
	Overview Section = iota
	Services
	API
	Rooms
	Users
	Devices
	Tokens
	Federation
	Appservices
	Media
	Tasks
	Reports
	Logs
	Settings
	Chat
	Audit
)

type Group int

const (
	ServerGroup Group = iota
	OperationsGroup
	MessagingGroup
)

func (s Section) String() string {
	switch s {
	case Overview:
		return "Overview"
	case Services:
		return "Services"
	case API:
		return "API"
	case Rooms:
		return "Rooms"
	case Users:
		return "Users"
	case Devices:
		return "Devices"
	case Tokens:
		return "Tokens"
	case Federation:
		return "Federation"
	case Appservices:
		return "Appservices"
	case Media:
		return "Media"
	case Tasks:
		return "Tasks"
	case Reports:
		return "Reports"
	case Logs:
		return "Logs"
	case Settings:
		return "Settings"
	case Chat:
		return "Chat"
	case Audit:
		return "Audit"
	default:
		return "Unknown"
	}
}

func (s Section) Group() Group {
	switch s {
	case Overview, Services, API, Rooms, Users, Devices, Tokens, Federation, Appservices, Media:
		return ServerGroup
	case Chat:
		return MessagingGroup
	default:
		return OperationsGroup
	}
}

func (g Group) String() string {
	switch g {
	case ServerGroup:
		return "SERVER"
	case OperationsGroup:
		return "OPERATIONS"
	case MessagingGroup:
		return "MESSAGING"
	default:
		return "OTHER"
	}
}

func Sections() []Section {
	return []Section{
		Chat,
		Overview, Services, API, Rooms, Users, Devices, Tokens, Federation, Appservices, Media,
		Tasks, Reports, Logs, Audit, Settings,
	}
}

type Column struct {
	Title string

	Width int

	Flex bool

	Right bool

	// State columns say what state a row is in, and take its colour.
	State bool
}

type Row struct {
	Cells []string

	// Ref identifies the record a live row shows, for acting on it: a user
	// ID, a user and device ID, and so on. Sample rows have none.
	Ref []string

	// SortKeys stand in for a column's cell when sorting, by column, where
	// the cell reads well but sorts badly, as "2 min ago" does.
	SortKeys map[int]string

	Detail []Field

	State State

	Marked bool
}

type Field struct {
	Label string
	Value string

	Emphasis State
}

type Listing struct {
	Columns []Column
	Rows    []Row

	Sort string

	// Note, when set, stands in the footer for the sort order: why the rows
	// are not live, or that the last refresh failed.
	Note string
}

type State int

const (
	NoState State = iota
	Running
	Done
	Failed
	Held
)

type Task struct {
	// ID is what the server calls the task, empty for a sample one.
	ID string

	Name  string
	State State

	// Cancellable is whether the server can still be asked to stop it.
	Cancellable bool

	// Progress is how much is done, from 0 to 1, or negative when nobody
	// knows.
	Progress float64

	Note string
}

// Finished is whether the task has run its course, well or badly.
func (t Task) Finished() bool { return t.State == Done || t.State == Failed }

type Server struct {
	Name    string
	URL     string
	Version string
	Admin   string
	State   State

	Status string

	Facts []Field
}
