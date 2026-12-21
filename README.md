# Bitshift

Bitshift is a command-line image converter that allows you to convert images to various formats, such as JPEG, PNG, ICO, GIF, BMP, TIFF, WebP, and AVIF.

Built in Go with Bubble Tea during [YSWS - TTY](https://tty.hackclub.com/)

![Screenshot of Bitshift](./docs/screenshot.png)

## Features

- Convert one or more images to different formats
- Image preview in the terminal, showing the estimated before and after sizes of the converted image
- Multiple conversion presets for image formats
- Sort, filter, and search for images in a directory
- The terminal interface can be operated with a mouse or just the keyboard
- Supported input formats: JPEG, PNG, ICO, GIF, BMP, TIFF, WebP, AVIF, HEIC
- Supported output formats: JPEG, PNG, ICO, GIF, BMP, TIFF, WebP, AVIF

## Installation

1. Download the latest version of Bitshift from [the releases page](https://github.com/CapyBlaze/Bitshift/releases/latest) based on your operating system (Windows, Linux, macOS)
2. Unzip the downloaded file
3. Run `bitshift`

    **Windows**:

    ```powershell
    .\bitshift.exe
    ```

    **Linux**:

    ```bash
    chmod +x bitshift
    ./bitshift
    ```

    **MacOS**:

    ```bash
    chmod +x bitshift
    ./bitshift
    ```

## Usage

`bitshift` opens in the Downloads folder by default.

1. Use `↑`/`↓` to navigate; press `Enter` to open a folder, or `Backspace` to go up one folder.
2. Select images using `Space` (`a` to select/deselect all)
3. Select a preset with `Tab`, and adjust the quality with `+`/`-`.
4. Press `Enter` to convert the selected images, or `Ctrl+C` to exit.

The converted files are saved next to the originals. Press `o` to save them in a subfolder named `bitshift_out`.

### The keys

| Key                 | Action                                                     |
| ------------------- | ---------------------------------------------------------- |
| `↑` `↓` / `k` `j`   | up / down                                                  |
| `Entrée`            | Open a folder / Convert the selected images                |
| `Backspace`         | parent file                                                |
| `Espace` / `a`      | check one image / check all                                |
| `Tab` / `Shift+Tab` | Next / Previous Preset                                     |
| `+` `-`             | quality                                                    |
| `c`                 | Custom settings (format, quality, maximum size, ICO sizes) |
| `o`                 | output directory: next to the original or `bitshift_out`   |
| `v`                 | View the before / after preview                            |
| `/`                 | search by name                                             |
| `s` / `r`           | sort (by name, size, type) / reverse the order             |
| `f`                 | Filter by file type                                        |
| `Échap`             | Clear the search and filter                                |
| `?`                 | help                                                       |
| `q`                 | leave                                                      |

Using the mouse: scroll with the scroll wheel, click to select a line, click on `[ ]` to check the image, double-click to open a folder

---

<p align="center">
  Made with ❤️ by <a href="https://github.com/CapyBlaze">CapyBlaze</a>
</p>

<p align="center" style="font-style: italic;">There's an Easter egg hidden in the program</p>
