package daemon

// prepareSignals: Windows children do not inherit signal dispositions.
func prepareSignals() {}

// exitOnSignals: nothing to do. The daemon cannot catch TerminateProcess;
// when it ends, the job objects it holds kill what its running commands
// started (see group).
func exitOnSignals(*groups) {}
