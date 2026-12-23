package setup

// ResolveAction matches biblematedata: a missing file is downloaded, a file
// with no recorded version is accepted as-is, and a recorded version that
// differs from GitHub is replaced.
func ResolveAction(localExists, force bool, recorded []string, hasRecord bool, remote []string) string {
	if !localExists || force {
		return "download"
	}
	if !hasRecord {
		return "seed"
	}
	if !sameParts(recorded, remote) {
		return "upgrade"
	}
	return "skip"
}

func sameParts(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
