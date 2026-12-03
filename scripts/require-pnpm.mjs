import { readFileSync } from "node:fs"

const { packageManager } = JSON.parse(readFileSync(new URL("../package.json", import.meta.url)))
if (process.env.npm_config_user_agent?.split(" ")[0] !== packageManager.replace("@", "/")) {
  console.error(`请使用 ${packageManager} 安装项目依赖。`)
  process.exit(1)
}
