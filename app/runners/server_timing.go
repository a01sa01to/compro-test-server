package runners

import (
	"fmt"
	"log"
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

	log.Printf("ServerTiming Start: %s", name)

	entry := serverTimingEntry{
		Name:      name,
		StartTime: time.Now(),
		Finished:  false,
	}
	st.list[name] = entry
}

func (st *ServerTiming) End(name string) {
	if entry, ok := st.list[name]; ok && !entry.Finished {
		log.Printf("ServerTiming End: %s", name)

		entry.Dur = time.Since(entry.StartTime).Milliseconds()
		entry.Finished = true
		st.list[name] = entry
	} else {
		panic("server timing entry not found or already finished: " + name)
	}
}

func (st *ServerTiming) String() string {
	result := ""
	for _, entry := range st.list {
		log.Printf("ServerTiming Entry: %+v", entry)
		if entry.Finished {
			result += fmt.Sprintf("%s;dur=%d,", entry.Name, entry.Dur)
		}
	}
	log.Println(result)
	return result[:len(result)-1]
}
