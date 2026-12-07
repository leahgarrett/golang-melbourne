# Word count challenge

Count the words in a book as fast as you can. Two versions to compare:

- [`simple/`](simple/): reads byte by byte.
- [`copilot/`](copilot/): a version written by GitHub Copilot.

## Try it

Download a book from Project Gutenberg, e.g. [The Adventures of Sherlock Holmes](https://www.gutenberg.org/ebooks/1661) (Plain Text UTF-8), then:

```bash
go run ./workshops/word-count/simple sherlock.txt
go run ./workshops/word-count/copilot sherlock.txt
```

Can you make it faster? PRs with your own version welcome: add a folder.
