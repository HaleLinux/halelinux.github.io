# The website of Hale

https://halelinux.github.io, in English and Turkish.

The front page is `templates/home.html`; its sentences and questions are in `content.go`. It can wear Hale's ready
designs: the colours are in `assets/looks.css`, taken from the repository
[design](https://github.com/HaleLinux/design), and the pictures in `assets/looks/` are real ones.
Version, label, address, size and sum of the medium are in `release.go` and nowhere else. The documents are not here: they come from the repository
[hale](https://github.com/HaleLinux/hale), and the site takes them over with the next push here, or
with *Run workflow* under *Actions*. Nothing runs by a timer.

    go run .          # builds into build/, with ../hale beside this repository
    go test .         # every link and every heading that a link names

The fonts are under the SIL Open Font License, see `assets/fonts`.

## Licence

GPL-3.0-or-later, see `LICENSE`. The texts and pictures are under CC BY-SA 4.0.
