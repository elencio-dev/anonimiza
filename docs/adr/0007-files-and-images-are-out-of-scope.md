# Files and images are out of scope

The library examines text. It does not open PDF, Word or spreadsheet files, and does not read text in images or audio.

Opening documents would require large dependencies and a parser for each format, exposed to files from unknown sources. Reading images requires a model, and its mistakes would add to those of detection. In both cases, putting the protected text back in the original file is another problem, with its own ways of leaking: metadata, hidden layers and earlier revisions.

Whoever needs it should extract the text with a tool of their choice, anonymize it, and send the text instead of the file. By default, embedded files are sent unchanged, as decided in ADR 0003. `Strict` refuses requests that have them, for those who prefer an error to a file that nobody examined.
