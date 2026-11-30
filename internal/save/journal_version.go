package save

import (
	"encoding/hex"
	"strconv"
	"strings"
)

// otherVersionJournal settles a journal that another version of the editor kept (RestoreJournal, the caller holds s.mu). An older journal whose write already landed (it is of this save, its Writing is the
// file on disk now, and it holds no edit made after that write) has nothing left to put back: it is removed without a notice, so the person is not told that changes "could not be put
// back" that are in the file. Any other journal is set aside and reported, as before; the reason lists what it held, as the reason of an incomplete journal does, so the person knows
// what to make again. A journal of a newer version is never judged here: its edits are not known to this build. An older journal of a version with notes (notesSince) hands over the notes
// of the edits that are in the file, and a reason for setting it aside then lists only the edits that are not: one that is in the file must not be made a second time.
//
// A journal that began a write (Writing) and finds the file changed since, neither the one the edits were based on (BaseHash) nor the one they were written as, cannot tell whether that
// write landed: the game saved after it, and a crash between the file replace and the removal of the journal looks like a crash before the replace (#1256). The reason then says that the
// changes may already be in the file instead of telling the person to make them again, and an older journal of a version with notes hands over the notes of the edits that write held (as
// notes that may have been handed over before: Note.Again, which a sink applies only where applying twice is safe), because a raise that does not know what was paid can pay it twice.
// The edits made after that write (WritingOps says how many it held) cannot be in the file, so the reason says to make those again and only the others may already be in it (#1280; not for a journal of a newer version, whose count this build does not know). A journal of a newer version gets the same words and no notes, also when its Writing is the file on disk (its meaning there is not known to this build). A journal whose write cannot have landed (the file is still the one it was based on) still says to make them again.
func (s *Save) otherVersionJournal(j journalFile) *Restored {
	held := j.Ops
	disk := hex.EncodeToString(s.diskHash[:])
	ours := len(j.Ops) > 0 && samePath(j.Path, s.Path)
	if j.Version < journalVersion && j.Writing != "" && j.Writing == disk && ours {
		written := j.Ops
		if n := j.WritingOps; n > 0 && n < len(written) {
			written = written[:n]
		}
		if j.Version >= notesSince {
			s.deliverRecNotes(written) // these edits are in the file: their notes are handed over, whether the journal is dropped or set aside
			held = j.Ops[len(written):]
		}
		if len(written) == len(j.Ops) {
			s.writing = j.Writing // if the file cannot be removed now (in use), the mark says the edits were written as this file, so the next start drops it quietly too (dropJournal)
			s.dropJournal()
			return nil
		}
	}
	why := "it was kept by a different version of the editor, so its changes were not put back"
	list := descsOf(held)
	if j.Writing != "" && (j.Writing != disk || j.Version > journalVersion) && j.BaseHash != disk && ours {
		if j.Version < journalVersion && j.Version >= notesSince {
			written := j.Ops
			if n := j.WritingOps; n > 0 && n < len(written) {
				written = written[:n]
			}
			s.deliverRecNotes(written)
		}
		n := j.WritingOps
		if j.Version <= journalVersion && n > 0 && n < len(j.Ops) {
			// the edits made after that write cannot be in the file (they were queued once it began): only the edits it held may be (#1280)
			why += "; it held: " + descsOf(j.Ops[:n]) + ". They may already be in the file"
			why += ". It also held, made after the editor began writing: " + descsOf(j.Ops[n:]) + ". Make them again"
		} else if list != "" {
			why += "; it held: " + list + ". They may already be in the file"
		}
		return saysWhatToDo(s.skipJournal(why), list != "")
	}
	if list != "" {
		why += "; it held: " + list + ". Make them again"
	}
	return saysWhatToDo(s.skipJournal(why), list != "")
}

// saysWhatToDo marks the notice of a set-aside journal whose reason carries its own instruction (which edits may already be in the file, which to make again), so the page does not add
// its fixed "Make it again." after it (#1300): that would tell the person to redo the edits that may already be in the file. Set by the reason being built, never by matching its words.
func saysWhatToDo(r *Restored, says bool) *Restored {
	if says && r != nil && len(r.Conflicts) == 1 {
		r.Conflicts[0].SaysWhatToDo = true
	}
	return r
}

// descsOf lists the descriptions of queued edits for a notice: the first five, then how many more.
func descsOf(ops []opRec) string {
	var d []string
	for i, o := range ops {
		if i == 5 {
			d = append(d, "and "+strconv.Itoa(len(ops)-i)+" more")
			break
		}
		d = append(d, o.Desc)
	}
	return strings.Join(d, "; ")
}
