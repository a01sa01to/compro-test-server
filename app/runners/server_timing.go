package runners

import (
	"fmt"
	"time"
)

type serverTimingEntry struct {
	Name      string
	Dur       int64
	Finished  bool
	StartTime time.Time
}

type ServerTiming struct {
	list map[string]serverTimingEntry
}

func (st *ServerTiming) Start(name string) {
	if st.list == nil {
		st.list = make(map[string]serverTimingEntry)
	}
	if _, ok := st.list[name]; ok {
		panic("server timing entry already exists: " + name)
	}

	entry := serverTimingEntry{
		Name:      name,
		StartTime: time.Now(),
		Finished:  false,
	}
	st.list[name] = entry
}

func (st *ServerTiming) End(name string) {
	if entry, ok := st.list[name]; ok && !entry.Finished {
		entry.Dur = time.Since(entry.StartTime).Nanoseconds()
		entry.Finished = true
		st.list[name] = entry
	} else {
		panic("server timing entry not found or already finished: " + name)
	}
}

func (st *ServerTiming) String() string {
	result := ""
	for _, entry := range st.list {
		if entry.Finished {
			result += fmt.Sprintf("%s;dur=%d.%d,", entry.Name, entry.Dur/int64(time.Millisecond), entry.Dur%int64(time.Millisecond))
		}
	}
	return result[:len(result)-1]
}
