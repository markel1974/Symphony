//go:build !js

package dynamic_throttle_rev1

import "time"

func (s *DynamicThrottle) updatePlatform() {
	targetWakeupTime := s.prev + s.frameInterval
	now := time.Now().UnixNano()
	currentLag := now - targetWakeupTime
	s.lagAccumulator += currentLag

	if s.lagAccumulator > lagThreshold {
		s.frameInterval += adjustmentStep
		s.lagAccumulator = 0
	} else if s.lagAccumulator < -lagThreshold {
		if s.frameInterval > s.idealFrameInterval {
			s.frameInterval -= adjustmentStep
		}
		s.lagAccumulator = 0
	}

	newBracket := int((s.frameInterval + s.idealFrameIntervalHalf) / s.idealFrameInterval)
	if newBracket < 1 {
		newBracket = 1
	}
	if newBracket != s.currentBracket {
		s.currentBracket = newBracket
	}

	sleepDuration := targetWakeupTime - now
	if sleepDuration > 0 {
		time.Sleep(time.Duration(sleepDuration))
	}
	s.prev = targetWakeupTime
	s.counter++
}
