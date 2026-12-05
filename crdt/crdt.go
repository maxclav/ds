package crdt

// mustID panics if id is empty, so a forgotten replica id fails in the
// constructor. LWWRegister also relies on it: its writer is "" until the
// first write.
func mustID(id string) {
	if id == "" {
		panic("crdt: empty replica id")
	}
}
