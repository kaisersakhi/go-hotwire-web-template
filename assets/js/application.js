// Entry point. Importing Turbo starts it; Stimulus controllers are
// registered below, one line per controller.
import "@hotwired/turbo"
import { Application } from "@hotwired/stimulus"

import FlashController from "controllers/flash_controller.js"

const application = Application.start()
application.register("flash", FlashController)
