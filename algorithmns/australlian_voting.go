package algorithmns

func runElection(candidates []string, ballots [][]int) []string {
	numCandidates := len(candidates) - 1
	numBallots := len(ballots)
	eleminated := make([]bool, len(candidates)) // Track eliminated candidates

	// Continue until a winner is found or all remaining candidates are tied
	for {
		// Count first-choice votes for each candidate
		votes := make([]int, len(candidates))
		for _, ballot := range ballots {
			// Find the highest-ranked non-eliminated candidate for this ballot
			for rank := 1; rank <= numCandidates; rank++ {
				candidate := ballot[rank]
				if !eleminated[candidate] {
					votes[candidate]++
					break
				}
			}
		}

		// Check if any candidate has more than 50% of the votes
		majority := numBallots / 2
		var winners []string

		for i := 1; i < len(candidates); i++ {
			if !eleminated[i] && votes[i] > majority {
				// We have a winner
				return []string{candidates[i]}
			}
		}

		// Find the minimum vote count among non-eleminated candidates
		minVotes := numBallots + 1
		for i := 1; i < len(candidates); i++ {
			if !eleminated[i] && votes[i] < minVotes && votes[i] > 0 {
				minVotes = votes[i]
			}
		}

		// Count how many candidates remain and have the minimum votes
		lowestCandidates := 0
		remaningCandidates := 0

		for i := 1; i < len(candidates); i++ {
			if !eleminated[i] {
				if !eleminated[i] {
					remaningCandidates++

					if votes[i] == minVotes {
						lowestCandidates++
					}
				}
			}
		}

		// If all remaining candidates are tied (either for lowest or all tied)
		if lowestCandidates == remaningCandidates {
			// It's a tie among all remanining candidates
			for i := 1; i < len(candidates); i++ {
				if !eleminated[i] {
					winners = append(winners, candidates[i])
				}
			}

			return winners
		}

		// Eleminate candidate with lowest votes
		for i := 1; i < len(candidates); i++ {
			if !eleminated[i] && votes[i] == minVotes {
				eleminated[i] = true
			}
		}

	}

}
