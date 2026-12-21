package handler

// openAPIPathFragments lists the per-domain path builders. Every fragment owns
// a disjoint set of path keys; openAPIPaths merges them.
var openAPIPathFragments = []func() map[string]interface{}{
	openAPIPathsAuth,
	openAPIPathsConversations,
	openAPIPathsAgent,
	openAPIPathsMultiAgent,
	openAPIPathsAgentLoop,
	openAPIPathsBatchTasks1,
	openAPIPathsBatchTasks2,
	openAPIPathsAssets,
	openAPIPathsProjects,
	openAPIPathsVulnerabilities,
	openAPIPathsRoles,
	openAPIPathsSkills,
	openAPIPathsMonitor,
	openAPIPathsSystem,
	openAPIPathsConfig,
	openAPIPathsStorage,
	openAPIPathsExternalMcp,
	openAPIPathsAttackChain,
	openAPIPathsKnowledge1,
	openAPIPathsKnowledge2,
	openAPIPathsMessages,
	openAPIPathsFofa,
	openAPIPathsTerminal,
	openAPIPathsWebshell,
	openAPIPathsChatUploads,
	openAPIPathsRobot,
	openAPIPathsMcp,
	openAPIPathsDeepAssessments,
	openAPIPathsWebhooks,
	openAPIPathsCveValidation1,
	openAPIPathsCveValidation2,
}

// openAPIPaths assembles the per-domain path fragments.
func openAPIPaths() map[string]interface{} {
	fragments := make([]map[string]interface{}, 0, len(openAPIPathFragments))
	for _, build := range openAPIPathFragments {
		fragments = append(fragments, build())
	}
	return mergeOpenAPIFragments(fragments...)
}
