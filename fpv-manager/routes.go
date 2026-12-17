package main

import "net/http"

func (a *App) registerRoutes(mux *routeMux) {
	for _, o := range photoOwners {
		mux.HandleFunc("POST /"+o.Prefix+"/{id}/photos", a.photoUpload(o))
	}
	mux.HandleFunc("GET /static/fonts/{name}", handleFont)
	mux.HandleFunc("GET /photos/{id}", a.handlePhotoServe)
	mux.HandleFunc("POST /photos/{id}/delete", a.handlePhotoDelete)
	mux.HandleFunc("POST /photos/{id}/note", a.handlePhotoNote)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		http.Redirect(w, r, "/drones", http.StatusFound)
	})

	mux.HandleFunc("/drones", a.handleDrones)
	mux.HandleFunc("/drones/new", a.handleDroneNew)
	mux.HandleFunc("POST /drones/shelve", a.handleDronesShelve)
	mux.HandleFunc("/drones/{id}", a.handleDroneDetail)
	mux.HandleFunc("POST /drones/{id}/save", a.handleDroneSave)
	mux.HandleFunc("POST /drones/{id}/batteries", a.handleDroneBatteries)
	mux.HandleFunc("/drones/{id}/edit", a.handleDroneEdit)
	mux.HandleFunc("POST /drones/{id}/delete", a.handleDroneDelete)
	mux.HandleFunc("POST /drones/{id}/quick-flight", a.handleQuickFlight)
	mux.HandleFunc("POST /drones/{id}/log", a.handleDroneLogAdd)
	mux.HandleFunc("POST /drone-log/{id}/delete", a.handleDroneLogDelete)
	mux.HandleFunc("POST /drone-log/{id}/edit", a.handleDroneLogEdit)

	mux.HandleFunc("/inventory", a.handleInventory)
	for _, pt := range partTypes {
		mux.HandleFunc("/"+pt.URL+"/new", a.partNew(pt))
		mux.HandleFunc("/"+pt.URL+"/{id}/edit", a.partEdit(pt))
		mux.HandleFunc("POST /"+pt.URL+"/{id}/delete", a.partDelete(pt))
		mux.HandleFunc("POST /"+pt.URL+"/{id}/adjust", a.partAdjust(pt))
	}

	mux.HandleFunc("/props", a.handleProps)
	mux.HandleFunc("/props/new", a.handlePropNew)
	mux.HandleFunc("/props/{id}/edit", a.handlePropEdit)
	mux.HandleFunc("POST /props/{id}/delete", a.handlePropDelete)

	mux.HandleFunc("/batteries", a.handleBatteries)
	mux.HandleFunc("GET /packs/{id}", a.handlePack)
	mux.HandleFunc("POST /packs/{id}", a.handlePackAction)
	mux.HandleFunc("POST /pack-readings/{id}/delete", a.handlePackReadingDelete)
	mux.HandleFunc("/batteries/new", a.handleBatteryNew)
	mux.HandleFunc("/batteries/{id}/edit", a.handleBatteryEdit)
	mux.HandleFunc("POST /batteries/{id}/delete", a.handleBatteryDelete)
	mux.HandleFunc("POST /batteries/{id}/adjust", a.handleBatteryAdjust)

	mux.HandleFunc("/log", a.handleLog)
	mux.HandleFunc("/log/new", a.handleSessionNew)
	mux.HandleFunc("GET /field", a.handleField)
	mux.HandleFunc("GET /log/import", a.handleVideoImportPage)
	mux.HandleFunc("POST /log/import", a.handleVideoImport)
	mux.HandleFunc("/log/{id}", a.handleSessionDetail)
	mux.HandleFunc("/log/{id}/edit", a.handleSessionEdit)
	mux.HandleFunc("POST /log/{id}/delete", a.handleSessionDelete)
	mux.HandleFunc("POST /log/{id}/videos", a.handleVideoUpload)
	mux.HandleFunc("GET /videos/{id}", a.handleVideoServe)
	mux.HandleFunc("GET /videos/{id}/mobile.m3u8", a.handleMobilePlaylist)
	mux.HandleFunc("GET /videos/{id}/poster.jpg", a.handleVideoPoster)
	mux.HandleFunc("GET /videos/{id}/mobile/{name}", a.handleMobileSegment)
	mux.HandleFunc("POST /videos/{id}/delete", a.handleVideoDelete)
	mux.HandleFunc("POST /videos/{id}/note", a.handleVideoNote)
	mux.HandleFunc("POST /videos/{id}/drone", a.handleVideoDrone)

	mux.HandleFunc("/places", a.handlePlaces)
	mux.HandleFunc("/places/new", a.handlePlaceNew)
	mux.HandleFunc("/places/{id}", a.handlePlaceDetail)
	mux.HandleFunc("/places/{id}/edit", a.handlePlaceEdit)
	mux.HandleFunc("POST /places/{id}/delete", a.handlePlaceDelete)

	mux.HandleFunc("/settings", a.handleSettings)
	mux.HandleFunc("POST /settings/config", a.handleConfigSave)
	mux.HandleFunc("/brands/new", a.handleBrandNew)
	mux.HandleFunc("/brands/{id}/edit", a.handleBrandEdit)
	mux.HandleFunc("POST /brands/{id}/delete", a.handleBrandDelete)
	mux.HandleFunc("/sizes/new", a.handleSizeNew)
	mux.HandleFunc("/sizes/{id}/edit", a.handleSizeEdit)
	mux.HandleFunc("POST /sizes/{id}/delete", a.handleSizeDelete)
	mux.HandleFunc("/cells/new", a.handleCellNew)
	mux.HandleFunc("/cells/{id}/edit", a.handleCellEdit)
	mux.HandleFunc("POST /cells/{id}/delete", a.handleCellDelete)
	mux.HandleFunc("/radio-protocols/new", a.handleRadioProtocolNew)
	mux.HandleFunc("/radio-protocols/{id}/edit", a.handleRadioProtocolEdit)
	mux.HandleFunc("POST /radio-protocols/{id}/delete", a.handleRadioProtocolDelete)
	mux.HandleFunc("/mcus/new", a.handleMCUNew)
	mux.HandleFunc("/mcus/{id}/edit", a.handleMCUEdit)
	mux.HandleFunc("POST /mcus/{id}/delete", a.handleMCUDelete)

	mux.HandleFunc("/telemetry-loggers/new", a.handleTelemetryLoggerNew)
	mux.HandleFunc("/telemetry-loggers/{id}/edit", a.handleTelemetryLoggerEdit)
	mux.HandleFunc("POST /telemetry-loggers/{id}/delete", a.handleTelemetryLoggerDelete)

	mux.HandleFunc("GET /api/v1/telemetry/health", a.telemetryAuth(a.handleTelemetryHealth))
	mux.HandleFunc("POST /api/v1/telemetry/flights", a.telemetryAuth(a.handleTelemetryCreate))
	mux.HandleFunc("PUT /api/v1/telemetry/flights/{id}/data", a.telemetryAuth(a.handleTelemetryData))

	mux.HandleFunc("POST /log/{id}/checklist", a.handleSessionChecklistSave)

	mux.HandleFunc("/checklist-items/new", a.handleChecklistItemNew)
	mux.HandleFunc("/checklist-items/{id}/edit", a.handleChecklistItemEdit)
	mux.HandleFunc("POST /checklist-items/{id}/delete", a.handleChecklistItemDelete)

	mux.HandleFunc("/stats", a.handleStats)

	mux.HandleFunc("/weather", a.handleWeather)
}
