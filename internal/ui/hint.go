package ui

// The hint in the header of a scene.
//
// While the scene runs the hint says how to leave. Once the scene is over it
// says that the picture waits: a scene holds its last frame on the screen
// until a key is pressed, so the presenter can talk over the finished
// picture and the show moves on when they are ready.
const (
	quitHintText = "   q / esc / ctrl+c to quit"
	waitHintText = "   press any key to continue"
)

// keyHint is the hint in the header of a scene.
//
// The done flag says whether the scene is over. The hint is one line in
// either case, so the layout of the scene does not move when the scene ends.
func keyHint(theme Theme, done bool) string {
	if done {
		return theme.Dim.Render(waitHintText)
	}
	return theme.Dim.Render(quitHintText)
}
