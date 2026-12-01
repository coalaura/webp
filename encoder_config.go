// Copyright 2026 github.com/coalaura. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package webp

/*
#include "webp.h"
*/
import "C"

import "errors"

func encoderConfig(opt *Options, animation bool) (C.WebPConfig, error) {
	var config C.WebPConfig

	method, targetSize, alphaQuality, autoFilter, useThreads, quality, lossless, exact, level, err := encodeSettings(opt)
	if err != nil {
		return config, err
	}

	// Legacy still encodes use lossless quality 100; animations use Options.Quality.
	if lossless && !animation {
		quality = 100
	}

	if animation && opt == nil {
		useThreads = false
	}

	initialized := C.WebPConfigInit(&config)
	if initialized == 0 {
		return config, errors.New("webp: init config failed")
	}

	config.lossless = C.int(boolToInt(lossless))
	config.method = C.int(method)
	config.quality = C.float(quality)

	if lossless && level >= 0 {
		// The preset overrides both method and quality on an initialized config.
		initialized = C.WebPConfigLosslessPreset(&config, C.int(level))
		if initialized == 0 {
			return config, errors.New("webp: invalid lossless level")
		}
	}

	config.exact = C.int(boolToInt(exact))
	config.target_size = C.int(targetSize)
	config.alpha_quality = C.int(alphaQuality)
	config.autofilter = C.int(boolToInt(autoFilter))
	config.thread_level = C.int(boolToInt(useThreads))

	valid := C.WebPValidateConfig(&config)
	if valid == 0 {
		return config, errors.New("webp: invalid encoder config")
	}

	return config, nil
}
