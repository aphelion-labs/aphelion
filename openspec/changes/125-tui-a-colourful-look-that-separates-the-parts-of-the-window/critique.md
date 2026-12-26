# Critique from the pictures alone

Pictures are named by their number (01 to 09). Colours and contrast ratios were measured in the pictures.

## Step 1: the nine pictures (written before the editor picture was opened)

### What the eye does, before reading

- **01 list alone.** First the yellow, top left and again in the middle. Second the big white cross of lines. Third nothing: two thirds of the screen is black. The right side reads as one column of equal white lines, not as sections.
- **02 list and code.** First the editor: it has all the colour and the only raised background. Second its pink and blue corners. Third the yellow in the list. The left column comes last and reads as one long white text cut by two lines.
- **03 all three, agent has the focus.** First the red and green bars, second the lilac label and bold question, third the editor's bottom bar. The left column again comes last. The left column and the agent area look like one black sheet with a thin line in it; the editor looks like a card on top of that sheet.
- **04 all three, code has the focus.** The same as 03. I had to compare the two pictures to find what differs: line colour, two titles, the cursor block, the bottom line.
- **05 folder question.** First the editor. I found the question only by looking for the cursor block.
- **06 quit question.** First the red and green bars, then the bold question about gift cards. That is the wrong question: the program is asking something else, in plain white on the left.
- **07 key help.** Nothing leads. One even block of white.
- **08 light.** First the black editor block. The parts are easier to tell apart here than in any dark picture, by accident, because one of them has a very different background.
- **09 small.** First the editor's blue bar, then the yellow. Full, but not worse than the large one; the large one just adds empty space.

### Telling the parts apart

- The left column, the agent area and the bottom line all have the same background (#000000). The editor is #161616, a ratio of 1.16 to 1. The only separation is a line one cell wide.
- Text runs up to that line from both sides. In 03 "no answer" ends one cell left of it and "What should happen" starts directly right of it. The agent's text cannot move by itself, but the area could have a margin.
- Inside the left column the header, the list and the details are three different things with the same background, the same white and the same line between them. Those lines stop one cell short of the vertical line, so they look neither joined nor deliberately apart.
- The agent draws its own horizontal lines. In 03 there are six horizontal lines: the top frame, two rules in the column, the agent's title line, and two of the agent's own. Only the last two are grey, so the weight does not say which ones divide areas.
- The bottom line has no background. In 03 the agent's "Enter to select · ↑/↓ to navigate · Esc to cancel" is directly above the program's "alt: w list g code n next s full", in the same style with the same dots. Two key lines, two owners, no sign of which is which.

### Hierarchy and contrast

- Nearly everything in the program's own parts is one white (#f2f2f2, 18.8 to 1 on black): section labels, values, times, states, lines, key names, what the keys do. There is no quieter level. When everything is at full contrast, nothing is important.
- The lines are as bright as the text and brighter than the focus colour (18.8 against 10.6). The frame that does *not* have the focus is the brighter one. That is upside down.
- Details (02, 03): "Why", "Folder", "Branch" and what stands under them differ only by a two-cell indent. The label is as loud as the answer.
- 01: the one thing the developer has to decide on, the command waiting for permission, is a plain white line under the heading "Latest action, no result yet". It is the most important text on the screen and looks like a log entry. Nothing near it says how to answer.
- 07: keys and descriptions have the same colour and weight; the first group has no heading, the second has one ("Marks") that looks like a key.

### Colour and what it means

- Yellow means "waits for you", everywhere in the dark theme. Clear and good.
- Teal means too much: the program's name, the selected session, the title of the details, the frame with the focus. In 03 the name, the selected row and the details title are teal in the column that does *not* have the focus. The editor also uses a close cyan (#3ddbd9) for ordinary code, so teal is no signal next to it.
- 08: the waiting state loses its colour. "3 waiting" and "!" are brown, but "permission", "question" and "Waiting for your answer" are bold black. The same state has two looks in one picture. The brown (4.1 to 1) and the green (4.5 to 1) are the weakest texts of the column although they mark the most important things.
- working, idle, exited, compacting: all the same white. One has to read seven words to see which agents are alive.

### Focus

- It is carried by the colour of a one-cell line and one title. That is little for the question "where do my keys go", which one asks hundreds of times a day.
- The line changes colour halfway. 02 and 05: the list has the focus, the vertical line is teal to the middle and white below, though nothing changes there. In 06, also with the list focused, it is teal all the way. In 04 the teal runs one row too far and colours the stub left of the agent's title, whose text is white. A newcomer reads the break as a border between two things.
- The list has no title that could change colour; the code and the agent have one. So focus is hardest to see on the list.
- The selected row looks the same whether the list has the focus (02) or not (03).
- 01 shows no focus at all. With one area that is logical, but it looks different from the rest.

### Density, white space, alignment

- The left column has four left edges: details headings and ▶ at 0, header and "!" at 1, values at 2, names at 3. The details start further left than the list they belong to.
- Details spend three rows on every fact: label, value, blank. "Branch / gift-cards / blank". In 09 they take more than half of the column, while the thing they describe is visible on the right.
- In 01 the details have a very wide area and use a narrow strip at the top.
- Name and state in the list are far apart for short names (gift-cards, idle), with nothing that leads the eye along the row.

### Marks and icons

- "?" has three meanings: the help key, "a state I do not know" ("? compacting") and, for anybody who has not read the help, "has a question", directly under a row that says "question". The last is the natural reading and it is wrong.
- "!" and "▶" are adjacent without a gap ("▶!"), and read as one mark.
- Only waiting has a mark. Working, idle and exited have an empty place there, though a mark could be seen faster than a word.
- "g agent n next s full" (bottom line): keys and words cannot be told apart; it reads as a sentence.

### Consistency between the situations

- Opening the code moves things: the header goes from the full width into the column, the list goes down one row, the details jump from the right to below the list (01 to 02). One loses the place where one was reading.
- The code's title is "gift-cards", the agent's is "gift-cards · agent". One names its kind and the other does not.
- 03 shows "gift-cards" six times: row, details title, branch, code title, editor's bar, agent title. 02 is worse: the title says "faster-search", the editor's bar says "gift-cards" (a branch), and in 03 "gift-cards" is another session in the same folder. A newcomer would think the wrong code is open.
- 05 and 06: the bottom line still offers "enter open · a new · q quit" while enter means start and, in 06, "any other key keeps everything". The program contradicts itself at the moment when a wrong key costs something. 07 has the same fault.
- 01 says "? keys · q quit" twice, top right and at the bottom.

### Cut text

- 02 to 06: the header ends in "? …", the remains of "? keys · q quit". It means nothing.
- 09: "3 waitin…" is cut while "aphelion" and "8 sessions" stay whole. The least important words survive.
- 09: three names are cut ("fix-login-redir…") while the state column keeps the width of its longest word, "? compacting".

### Questions the program asks

- 06: "Unsaved" is in the same place, colour and shape as "Latest action". There is no sentence that asks "Quit?". The answer line is last and wraps. The loss of a file is announced more quietly than a waiting agent.
- 05: the folder field is a line of text with a cursor. It does not look like a field, and does not look different from the details it replaced.

### Works well, has to stay

- The arrangement: list left, code above, agent below. Understood in a second.
- Waiting sessions first, bold, yellow, with a mark *and* a word, so it does not depend on colour alone.
- The number of waiting sessions in the header.
- States as plain words, times as clock times, sentences without jargon (except "hook", "registry", "transcript", see below).
- Titles set into the line: they cost no extra row.
- The cursor is only drawn where the keys go (04, 05).
- Few colours. The answer to the problems is not a rainbow; the editor and the agent bring enough colour.

### Unsure

- "(hook)", "(registry)", "(transcript)": I take them for the source of the information. Whether a user needs them I cannot judge; as a newcomer I do not.
- "idle 60s+" next to "idle": I cannot tell which is longer or whether I should care.
- I cannot see how the list looks with twenty sessions, or what a session looks like that has just finished.
- Pictures show no motion. A "working" mark that moves may help or may annoy.

## Step 2: the editor alone (picture 10)

### What the eye does

First the block of code, second the yellow and pink names in the tree, third the blue corner at the bottom left. The tree is one thing and the code another before I have read a word.

### Better at a glance

- **Areas are surfaces, not frames.** The tree is #0e0e0e, the code #161616, and there is no line between them at all. The step is only 1.07 to 1, *smaller* than the 1.16 between the program's black and the editor. It works because every area has its own background, no two neighbours share one, and nothing brighter competes with the edge.
- **Margins.** The tree starts about four cells from the edge. Its text never touches the code.
- **Three or more levels of loudness.** Line numbers, comments and guides are dark grey, inactive tab grey, current things white. The eye skips the quiet ones.
- **A mark at the start of each row**, in a fixed place beside the name, says what the row is. One sees folder, file, changed without reading.
- **The current row has a background**, not only a coloured name.
- **The bottom bar is a surface** in blocks: mode, file, branch, folder. One finds a fact by its place and shape.

### Worse at a glance

- The marks ✗ and ★ must be learnt; "permission" and "question" need no learning.
- Colour has more than one meaning: yellow is a new folder and also README.md; blue is a folder and also a keyword.
- The background of the current row in the tree is so faint that I nearly missed it.
- Which area has the focus is shown by the cursor alone. The teal line of the program is better than that.
- Nothing in it calls for attention the way the yellow rows do.

### To learn without copying

Backgrounds instead of lines, a margin, a quiet level for secondary text, one mark per row in a fixed place, a background for the selected row, a bottom bar that is a bar. Not to take over: the number of colours, the coloured corner blocks, marks without words.

## Step 3: problems ranked by harm over hours

1. **The program's own areas are one black sheet.** 03, 04, 06, 09: left column, agent, bottom line, all #000000; list and details inside the column too. *Direction:* a background of its own for the left column and for the bottom line, a margin of one cell between areas, a difference between list and details; then most lines can go.
2. **Everything is equally loud.** 01, 02, 03 details; 07 whole picture; white lines everywhere. *Direction:* three levels: what matters, normal, quiet. Labels, times, sources, exited sessions and lines without focus go to quiet.
3. **Focus is too weak and partly wrong.** 03 against 04; vertical line in 02 and 05 (teal ends in the middle), stub at the agent's title in 04; no title on the list. *Direction:* mark the whole area that has the focus (title bar or edge over its full length), give the list a title, show the selected row more quietly when the list has no focus.
4. **The quit and folder questions look like details, and the bottom line contradicts them.** 06 and 05, left column below the list, and the bottom line. *Direction:* a surface that belongs only to questions, the question as a sentence, unsaved file in the warning colour, its keys in the bottom line and no others.
5. **Session states have to be read word by word.** List in 01 to 09: working, idle, exited look the same; "?" looks like "question"; "▶!" merge. *Direction:* one mark per state in a fixed place *beside* the word, exited quiet, another mark for unknown, selection by background.
6. **What the agent wants is buried.** 01, right, fourth line of text: the command that waits for permission stands under "Latest action, no result yet", with no hint how to answer. *Direction:* request directly under "Waiting for your permission", with the key that leads to it; reason and source below, quiet.
7. **Key lines cannot be parsed and useful words are cut.** Bottom line everywhere ("g agent n next s full"); 03 the agent's key line directly above it; header "? …" in 02 to 06, "3 waitin…" in 09. *Direction:* keys and words in two levels, a separator between all pairs, drop whole items by importance and never cut inside one; the number of waiting sessions is the last to be dropped.
8. **Colour and names carry several meanings.** Teal for name, selection, details title and focus (03); waiting loses its colour in 08; "faster-search" above code whose bar says "gift-cards" (02), which is also a session (03). *Direction:* teal only for focus or only for selection; one look for waiting in both themes; the titles say what kind of area it is.

### Where my wishes pull against each other

- **Backgrounds (1) against unknown themes.** A step that is right on black disappears or looks dirty on another theme (08), and the editor's background cannot be known in advance: a column in the same shade as the editor would merge with it. A quiet line has to stay as a fallback.
- **The agent's text brings no background.** If the area gets one, places the agent paints itself may show as patches. Safer to leave the agent on the terminal's background and change the column and the bottom line. I cannot verify this from pictures.
- **Quiet text (2) against readability.** Grey that is right in a dark room is lost on a poor screen or in 08. Quiet must still be readable: I would not go under 4.5 to 1. The editor's line numbers do, and should not be the model.
- **Margins (1) against 100 columns (09).** Each cell of margin costs names or code. There the details should give way first.
- **More marks (5) against few colours.** Marks for all states can drown "!", which is the best thing in the list. Only waiting may be yellow and bold; the others need shape, not colour.
- **Strong focus (3) against strong waiting.** Both want to be the loudest. Focus is asked for more often, waiting is more important; so they need different means: an area for focus, a colour for waiting.
- **A loud question (4) against keeping the code in view.** A panel over the middle would be seen but hide the file that is unsaved. In the column but on its own surface is my preference.
