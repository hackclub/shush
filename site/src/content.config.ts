import { defineCollection, z } from 'astro:content';
import { glob, file } from 'astro/loaders';

const guide = defineCollection({
      loader: glob({ pattern: "*.md", base: "./public" }),
});

export const collections = { guide };