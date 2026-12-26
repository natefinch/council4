import { lstat, mkdir, readdir, rmdir, statfs, unlink } from "node:fs/promises";
import os from "node:os";
import path from "node:path";

const GiB = 1024 ** 3;
// A unit can compile the registry several times and link multiple test binaries.
// Leave enough space to save the journal even when those builds overlap.
const reserve = 12 * GiB;

export async function productionCache(root) {
  const cache = path.join(root, ".cardwork", "go-build");
  for (const dir of [path.dirname(cache), cache]) {
    await mkdir(dir, { recursive: true });
    if (!(await lstat(dir)).isDirectory()) throw new Error(`Expected a real production directory: ${dir}`);
  }
  return cache;
}

// Go refreshes last-use timestamps at most hourly. Never walk into links or
// delete anything except Go's sharded action records and build outputs.
export async function pruneCache(cache, now = Date.now()) {
  if (!(await lstat(cache)).isDirectory()) throw new Error(`Invalid production cache: ${cache}`);
  const cutoff = now - 90 * 60_000;
  let bytes = 0;
  for (const shard of await readdir(cache, { withFileTypes: true })) {
    if (!shard.isDirectory() || !/^[0-9a-f]{2}$/.test(shard.name)) continue;
    const dir = path.join(cache, shard.name);
    const files = await readdir(dir, { withFileTypes: true });
    await Promise.all(files.map(async file => {
      if (!/^[0-9a-f]{64}-[ad]$/.test(file.name) || !file.name.startsWith(shard.name)) return;
      const name = path.join(dir, file.name);
      try {
        const info = await lstat(name);
        if (info.mtimeMs >= cutoff) return;
        if (info.isFile()) {
          await unlink(name);
          bytes += info.size;
        } else if (info.isDirectory() && file.name.endsWith("-d")) {
          // Go 1.26 caches a go run executable inside a data directory.
          // Go marks the directory, not its child, used on a cache hit.
          const entries = await readdir(name, { withFileTypes: true });
          if (entries.length !== 1 || !entries[0].isFile()) return;
          const executable = path.join(name, entries[0].name);
          const binary = await lstat(executable);
          if (!binary.isFile() || (!(binary.mode & 0o111) && !entries[0].name.endsWith(".exe"))) return;
          await unlink(executable);
          await rmdir(name);
          bytes += binary.size;
        }
      } catch (error) {
        if (error.code !== "ENOENT") throw error;
      }
    }));
  }
  return bytes;
}

export async function lowSpace(cache, shared) {
  for (const dir of new Set([cache, shared, process.env.GOTMPDIR || os.tmpdir()])) {
    const { bavail, bsize } = await statfs(dir);
    const free = bavail * bsize;
    if (free < reserve) return { dir, free, reserve };
  }
  return null;
}

export async function guardStorage(ctx, state, save, index, check) {
  for (let attempt = 0; ; attempt++) {
    const low = await check();
    if (!low) {
      delete state.lowSpace;
      return;
    }
    state.lowSpace = { index, ...low };
    await save();
    ctx.log(`Paused before unit ${index}: ${(low.free / GiB).toFixed(1)} GiB free at ${low.dir}. Free at least ${low.reserve / GiB} GiB total and resume this run.`);
    await ctx.pause(`low-space-v1-${index}-${attempt}`);
  }
}
