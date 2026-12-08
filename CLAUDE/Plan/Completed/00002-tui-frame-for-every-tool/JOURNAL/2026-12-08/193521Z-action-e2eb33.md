## 19:35 · action · — — frame.Line and frame.Typing built

frame.Line and frame.Typing are built. The first version used Bubbles' textinput, which needs a new third-party module (atotto/clipboard) that the module does not hold; the line is edited in the package instead, at the end of the text only, so the kit's dependency set does not grow for one input. Typing wraps another package's editor so the frame's q, ? and a Stack's Esc reach it; pathinput itself still draws its own heading and ends the program on Esc, so hosting it is its own task (3.5).
