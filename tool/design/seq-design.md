# Sequence: reading design.md once, its sections as views
**Requirements:** R641, R642, R643, R644, R645, R646

1. `ParseDesign(src)`
   1.1. Parse with the markdown base; the generation advances
   1.2. Read no section
2. A view is asked for: `Gaps()`, `Artifacts()` or `Documentation()`
   2.1. Its cached scan is current when the generation it scanned is the base's: return it
   2.2. Otherwise find the level-2 heading with the section's text, and the region to the next
        heading of level 2 or higher
   2.3. Read the region's rendered lines, skipping the heading's own
        2.3.1. Inside a code group, or one of its fence lines → content
        2.3.2. A `###` heading → the group of what follows
        2.3.3. A column-0 checkbox bullet → an entry: file, checkbox, code files after `→`,
               group, line, the spans of its line and its mark
        2.3.4. A blank line → nothing
        2.3.5. Anything else → unread, with its line
   2.4. Record the generation scanned
3. A write through the Gaps view
   3.1. The view mutates the one document and re-parses the base; the generation advances
   3.2. Every other view, asked for again, rescans at 2.2
4. `Unread()`: each view, asked for if it was not yet, then the base's open groups, by line
