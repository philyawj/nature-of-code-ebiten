# The Nature of Code: Go + Ebitengine

### 🩷 Featured in the official [Nature of Code Ports to Other Languages](https://natureofcode.com/resources/) 🩷

This repository contains ports of the [p5.js](https://p5js.org/) sketches from [*The Nature of Code*](https://natureofcode.com/) book by [Daniel Shiffman](https://shiffman.net/), published by No Starch Press® Inc., licensed under [CC BY-NC-SA 4.0](https://creativecommons.org/licenses/by-nc-sa/4.0/).

This project is non-commercial and distributed under the same license.

I've rewritten all 99 numbered examples from the second edition in [Go](https://golang.org/) using the [Ebitengine](https://github.com/hajimehoshi/ebiten) game engine.

The original p5.js examples can be found at [natureofcode.com/examples](https://natureofcode.com/examples/) and in the [noc-book-2 GitHub repository](https://github.com/nature-of-code/noc-book-2/tree/main/content/examples).

## How To Run

You will need to have [Go](https://golang.org/) installed (version 1.25.0 or newer). This project uses Ebitengine v2.10.7.

Each example is in its own directory with a `main.go` file. To run an example, navigate to its directory and run:

```sh
go run .
```

The directories follow the numbering in the book. For example, to run Example 3.10 from the root of this repository, you can use `go run ./03_oscillation/3_10_a_spring_connection`. Try dragging the bob and letting go.

## Things To Try

| Examples | Controls |
| --- | --- |
| 2.1–2.7 | Hold the mouse button for wind in 2.1–2.4, click to reset 2.5 or drag the attractor in 2.6 and 2.7. |
| 4.4, 4.8, 4.9 | Click to add emitters in 4.4. Move the mouse left and right to change the wind in the smoke examples. |
| 5.4, 5.6, 5.8 | Press Space to toggle the guide lines. Click to generate a new flow field in 5.4 or path in 5.8. |
| 5.9, 5.11, 5.12, 9.5 | Drag to add vehicles, boids or bloops. |
| 6.8, 6.11–6.15 | Drag a box in 6.8. Hold the mouse button to pull on the springs or move the attractor. In 6.14, use C for connections, P for particles and N for a new cluster. |
| 9.2, 9.3, 11.3 | Click to move the target. |
| 9.4 | Hover over your favorite flowers to increase their fitness, then click “evolve new generation.” |
| 10.2 | When you see “ready,” drag and release to classify the gesture. |
| 11.1, 11.2 | Click to lift the glider in 11.1. In 11.2 a population of gliders learns to navigate the same obstacles. |
| 11.4, 11.6 | Drag the slider at the bottom left to speed up the simulation. |

## No Additional Libraries

To keep things simple, I've chosen to use only [Go](https://golang.org/) and [Ebitengine](https://github.com/hajimehoshi/ebiten) for these examples. Where necessary, I've written my own simplified ported versions of [p5.js](https://p5js.org/) math functions and separate physics library functions, rather than relying on additional third-party libraries.

If you adapt these examples, feel free to modify the ported functions or substitute them with functions from another library.
