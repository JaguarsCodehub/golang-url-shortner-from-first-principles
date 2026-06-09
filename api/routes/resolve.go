package routes

import (
	"github.com/JaguarsCodehub/golang-url-shortner-from-first-principles/database"
	"github.com/go-redis/redis/v8"
	"github.com/gofiber/fiber/v2"
)

// ResolveURL returns a handler that resolves a short URL to the original.
// Minimal placeholder implementation to allow the project to build.

func ResolveURL(c *fiber.Ctx) error {
	url := c.Params("url")

	r := database.CreateClient(0)
	defer r.Close()

	value, err := r.Get(database.Ctx, url).Result()

	if err == redis.Nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "short url not found in db"})
	} else if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":  "error connecting to the database",
			"detail": err.Error(),
		})
	}

	rInr := database.CreateClient(1)
	defer rInr.Close()

	// increment the visit count for the short URL
	_, err = rInr.Incr(database.Ctx, url).Result()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":  "error connecting to the database",
			"detail": err.Error(),
		})
	}

	return c.Redirect(value, 301)
}
