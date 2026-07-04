package engine

import "edge_pulse_be/internal/domain/service"

func BuildExplanation(input service.SimulationEngineInput, result *service.SimulationEngineResult) []string {
	explanation := []string{
		"The simulator generated events based on the selected traffic pattern.",
		"Incoming events entered a bounded buffer before workers processed them.",
	}

	switch input.Scenario {
	case scenarioTrafficSpike:
		explanation = append(explanation, "During the traffic spike, incoming events exceeded processing capacity and the buffer started filling up.")
	case scenarioOverload, scenarioQueueVsRingBuffer:
		explanation = append(explanation, "The system entered overload because incoming traffic stayed above worker capacity for most of the simulation.")
	case scenarioSlowWorker:
		explanation = append(explanation, "Workers processed events more slowly, causing latency to rise even without a major traffic spike.")
	default:
		explanation = append(explanation, "Worker capacity stayed close to the incoming traffic pattern, keeping pressure comparatively low.")
	}

	if input.BufferStrategy == "ring_buffer" {
		explanation = append(explanation, "The ring buffer preferred newer events by overwriting older events when the buffer became full.")
	} else {
		explanation = append(explanation, "The queue buffer preserved older events, which can increase waiting time and latency under pressure.")
	}

	if result.DeadlineMissCount > 0 {
		explanation = append(explanation, "Some events missed their deadline because they stayed too long in the buffer before being processed.")
	} else {
		explanation = append(explanation, "Processed events stayed within their deadline during this run.")
	}

	explanation = append(explanation, "The final result shows how pressure affects latency, dropped events, and reliability.")
	return explanation
}
