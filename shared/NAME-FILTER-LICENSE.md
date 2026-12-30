# Public name filter word list

`shared/name-wordlist.json` is curated from the English list in
[LDNOOBW / List of Dirty, Naughty, Obscene, and Otherwise Bad Words](https://github.com/LDNOOBW/List-of-Dirty-Naughty-Obscene-and-Otherwise-Bad-Words),
created by Shutterstock.

License: Creative Commons Attribution 4.0 International (CC-BY-4.0),
https://creativecommons.org/licenses/by/4.0/

Changes: mild or ambiguous entries (for example "nude", "sexy", "escort", "swinger")
and non-word entries were removed, and a few abusive-name terms were added
("retard", "nazi", "hitler", "pedo" and similar). A short `substring` list marks
unambiguous long slurs that are matched inside longer tokens; every other word
matches whole tokens only.

The same module (`shared/namefilter.js`) runs in the registry Worker and in the web app.
