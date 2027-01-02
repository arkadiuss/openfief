package demo

// Version names what a load leaves in a demo's database: the dataset, and the history the
// scripted agent plays on it. The demo marker records it, and a demo of another version is loaded
// again (DecideLoad). Raise it when a load or the history gives other data than before, also when
// only the loader stores it differently; a new build that changes none of it keeps the version, and
// so the demo's data. Tests fail when the dataset, the owner's steps or the agent's year change
// and this doesn't.
const Version = "4"
