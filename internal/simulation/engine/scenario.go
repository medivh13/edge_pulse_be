package engine

const (
	scenarioNormalTraffic     = "normal_traffic"
	scenarioTrafficSpike      = "traffic_spike"
	scenarioSlowWorker        = "slow_worker"
	scenarioOverload          = "overload"
	scenarioQueueVsRingBuffer = "queue_vs_ring_buffer"
)

func processingTimeMsForScenario(scenario string) int {
	switch scenario {
	case scenarioSlowWorker:
		return 35
	case scenarioOverload, scenarioQueueVsRingBuffer:
		return 18
	default:
		return 10
	}
}

func rateForTick(scenario string, baseRate int, tick int, totalTicks int) float64 {
	rate := float64(baseRate)

	switch scenario {
	case scenarioTrafficSpike:
		firstSpikeTick := int(float64(totalTicks) * 0.30)
		lastSpikeTick := int(float64(totalTicks) * 0.70)
		if tick >= firstSpikeTick && tick < lastSpikeTick {
			return rate * 2.5
		}
		return rate
	case scenarioOverload, scenarioQueueVsRingBuffer:
		return rate * 3
	default:
		return rate
	}
}

func phaseForTick(scenario string, tick int, totalTicks int) string {
	switch scenario {
	case scenarioTrafficSpike:
		firstSpikeTick := int(float64(totalTicks) * 0.30)
		lastSpikeTick := int(float64(totalTicks) * 0.70)
		if tick < firstSpikeTick {
			return "normal"
		}
		if tick < lastSpikeTick {
			return "spike"
		}
		return "recovery"
	case scenarioSlowWorker:
		return "slow_processing"
	case scenarioOverload:
		return "overload"
	case scenarioQueueVsRingBuffer:
		return "comparison"
	default:
		return "normal"
	}
}
