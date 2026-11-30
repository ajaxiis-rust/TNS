# Concurrency Primitives

Total: 501 sites across 9 kind(s).

> Review these sites before any concurrent refactor.

## channel_send (82)

| Function | File | Detail |
|----------|------|--------|
| `runTunnelScript` | cmd/tns65/main.go:686 | done <- |
| `(*liveScoutSlot).Stream` | internal/birth/deep_scout_test.go:45 | ch <- |
| `TestWake` | internal/book/wake_test.go:128 | textCh <- |
| `TestWake` | internal/book/wake_test.go:129 | errCh <- |
| `TestTurnPriority` | internal/core/sched_test.go:137 | guardCh <- |
| `TestRunPipelinePromptTables` | internal/deepread/run_test.go:368 | errs <- |
| `checkHealth` | internal/embedserver/embedserver.go:136 | errCh <- |
| `(*Client).Lemmatize` | internal/lemmarpc/client.go:108 | s.writeCh <- |
| `(*Client).writeFailed` | internal/lemmarpc/client.go:248 | ch <- |
| `(*Client).pump` | internal/lemmarpc/client.go:263 | ch <- |
| `(*Client).pump` | internal/lemmarpc/client.go:276 | ch <- |
| `TestClientHungResident` | internal/lemmarpc/client_test.go:215 | firstDone <- |
| `TestConcurrentImportKeepsAll` | internal/library/library_test.go:143 | errs <- |
| `startEmbedServer` | internal/models/embed_test.go:34 | reqs <- |
| `DownloadFile` | internal/models/fetch.go:186 | errCh <- |
| `(*OpenAIClient).StreamParams` | internal/models/openai.go:192 | ch <- |
| `requestBodies` | internal/models/params_test.go:25 | bodies <- |
| `emitGeminiJSON` | internal/models/provider.go:446 | ch <- |
| `emitRawLines` | internal/models/provider.go:464 | ch <- |
| `(*fakeChat).Stream` | internal/models/provider_test.go:33 | ch <- |
| `(*Weaver).StreamParams` | internal/models/weaver.go:129 | ch <- |
| `chunkServer` | internal/models/weaver_test.go:26 | prompts <- |
| `(*liveSlot).Stream` | internal/paganel/deep_scout_test.go:48 | ch <- |
| `TestTablesIsolated` | internal/prompts/prompts_test.go:132 | errs <- |
| `(*fakeClient).StreamParams` | internal/providerroute/router_test.go:64 | ch <- |
| `(*child).run` | internal/supervisor/child.go:124 | waitCh <- |
| `(*fakeClock).After` | internal/supervisor/supervisor_test.go:48 | ch <- |
| `TestRestart` | internal/supervisor/supervisor_test.go:190 | crashCh <- |
| `(*Clock).Advance` | internal/testkit/clock.go:48 | t.ch <- |
| `TestFakeSlot` | internal/testkit/testkit_test.go:80 | done <- |
| `TestFeedbackEscalation` | internal/turn/feedback_test.go:88 | ch <- |
| `TestFeedbackEscalation` | internal/turn/feedback_test.go:115 | ch2 <- |
| `sceneChunk` | internal/turn/idiolect_test.go:16 | ch <- |
| `TestPipelineOnChunk` | internal/turn/pipeline_test.go:113 | ch <- |
| `(*notifiedClock).After` | internal/turn/safety_test.go:55 | c.after <- |
| `TestSilenceThreshold` | internal/turn/safety_test.go:73 | ch <- |
| `TestSilenceThreshold` | internal/turn/safety_test.go:79 | done <- |
| `TestSilenceThreshold` | internal/turn/safety_test.go:104 | done <- |
| `TestSilenceThreshold` | internal/turn/safety_test.go:133 | done <- |
| `TestSilenceThreshold` | internal/turn/safety_test.go:169 | ch <- |
| `TestSilenceThreshold` | internal/turn/safety_test.go:170 | ch <- |
| `TestWeaverGeoGate` | internal/turn/safety_test.go:207 | ch <- |
| `streamScene` | internal/turn/stream.go:73 | ch <- |
| `streamScene` | internal/turn/stream.go:80 | ch <- |
| `TestStream` | internal/turn/stream_test.go:65 | slot.ch <- |
| `TestStream` | internal/turn/stream_test.go:91 | ch <- |
| `TestStream` | internal/turn/stream_test.go:92 | ch <- |
| `TestStream` | internal/turn/stream_test.go:128 | ch <- |
| `TestStreamOnChunk` | internal/turn/stream_test.go:206 | ch <- |
| `TestStreamSceneOnChunk` | internal/turn/stream_test.go:239 | ch <- |
| `TestSedimentCandidateTagsReachBank` | internal/turn/stream_test.go:274 | ch <- |
| `TestWeaverCallJournal` | internal/turn/stream_test.go:380 | ch <- |
| `TestWeaverGunPlan` | internal/turn/troupe_test.go:324 | ch <- |
| `TestWeaverGunPlan` | internal/turn/troupe_test.go:355 | ch <- |
| `(chelnokClock).After` | internal/webapi/handlers_chat.go:55 | ch <- |
| `(*gatedChunkSlot).Stream` | internal/webapi/handlers_chat_test.go:688 | ch <- |
| `(*gatedChunkSlot).Stream` | internal/webapi/handlers_chat_test.go:691 | ch <- |
| `TestTurnStream` | internal/webapi/handlers_chat_test.go:782 | done <- |
| `TestTurnStream` | internal/webapi/handlers_chat_test.go:787 | done <- |
| `TestMcpForgeStop` | internal/webapi/handlers_mcp_test.go:896 | started <- |
| `TestMcpForgeStop` | internal/webapi/handlers_mcp_test.go:898 | canceled <- |
| `TestMcpForgeStop` | internal/webapi/handlers_mcp_test.go:905 | forgeDone <- |
| `(*Service).restartTelegramChannel` | internal/webapi/handlers_settings.go:917 | done <- |
| `TestTelegramBotForeignChatIgnored` | internal/webapi/telegram_commands_test.go:83 | loopCh <- |
| `TestTelegramBotForeignChatIgnored` | internal/webapi/telegram_commands_test.go:92 | tgCh <- |
| `TestStartTelegramLifecycle` | internal/webapi/telegram_runtime_test.go:47 | tgCh <- |
| `TestTelegramBotForwardsChat` | internal/webapi/tunnel_test.go:150 | loopCh <- |
| `TestTelegramBotForwardsChat` | internal/webapi/tunnel_test.go:158 | tgCh <- |
| `TestTelegramBotLongPoll` | internal/webapi/tunnel_test.go:233 | loopCh <- |
| `TestTelegramBotNoActiveWorld` | internal/webapi/tunnel_test.go:289 | tgCh <- |
| `TestTelegramBotNoActiveWorld` | internal/webapi/tunnel_test.go:305 | loopCalled <- |
| `TestTelegramBotSubscribeNews` | internal/webapi/tunnel_test.go:406 | tgCh <- |
| `TestTelegramBotSubscribeNews` | internal/webapi/tunnel_test.go:429 | done <- |
| `TestTelegramBotRoundTrip` | internal/webapi/tunnel_test.go:492 | loopCh <- |
| `TestTelegramBotRoundTrip` | internal/webapi/tunnel_test.go:514 | tgCh <- |
| `TestTelegramBotLoopbackErrorDoesNotStopPoll` | internal/webapi/tunnel_test.go:586 | tgCh <- |
| `TestTelegramBotRelaysTooLongHint` | internal/webapi/tunnel_test.go:646 | tgCh <- |
| `TestTelegramBotStaleTurnReplyNotSent` | internal/webapi/tunnel_test.go:709 | tgCh <- |
| `newCallbackBot` | internal/webapi/tunnel_test.go:785 | loopCh <- |
| `newCallbackBot` | internal/webapi/tunnel_test.go:796 | tgCh <- |
| `TestTelegramBotSignalErrorAnswer` | internal/webapi/tunnel_test.go:983 | tgCh <- |
| `(*fakeRouteSlot).StreamParams` | internal/workshop/routed_slot_test.go:39 | ch <- |

## goroutine (53)

| Function | File | Detail |
|----------|------|--------|
| `run` | cmd/tns65/main.go:239 | go  |
| `run` | cmd/tns65/main.go:284 | go run |
| `runTunnelScript` | cmd/tns65/main.go:685 | go  |
| `verneLaunchCore` | e2e/verne_test.go:411 | go  |
| `Birth` | internal/birth/birth.go:273 | go  |
| `TestWake` | internal/book/wake_test.go:126 | go  |
| `TestTurnPriority` | internal/core/sched_test.go:36 | go  |
| `TestTurnPriority` | internal/core/sched_test.go:80 | go  |
| `TestTurnPriority` | internal/core/sched_test.go:137 | go  |
| `TestTurnPriority` | internal/core/sched_test.go:148 | go  |
| `TestRunPipelinePromptTables` | internal/deepread/run_test.go:365 | go  |
| `checkHealth` | internal/embedserver/embedserver.go:136 | go  |
| `TestRotation` | internal/journal/journal_test.go:153 | go  |
| `(*Client).startLocked` | internal/lemmarpc/client.go:178 | go c.pump |
| `(*Client).startLocked` | internal/lemmarpc/client.go:179 | go c.writer |
| `TestClientHungResident` | internal/lemmarpc/client_test.go:213 | go  |
| `TestConcurrentImportKeepsAll` | internal/library/library_test.go:139 | go  |
| `DownloadFile` | internal/models/fetch.go:183 | go  |
| `(*OpenAIClient).StreamParams` | internal/models/openai.go:174 | go  |
| `(*ProviderClient).StreamParams` | internal/models/provider.go:358 | go  |
| `(*fakeChat).Stream` | internal/models/provider_test.go:29 | go  |
| `(*Weaver).StreamParams` | internal/models/weaver.go:119 | go  |
| `TestTablesIsolated` | internal/prompts/prompts_test.go:127 | go  |
| `(*child).run` | internal/supervisor/child.go:124 | go  |
| `TestSecondInstance` | internal/supervisor/lock_test.go:59 | go s.Run |
| `(*Supervisor).SwitchModel` | internal/supervisor/status.go:68 | go  |
| `(*Supervisor).SwitchModel` | internal/supervisor/status.go:78 | go  |
| `(*Supervisor).Run` | internal/supervisor/supervisor.go:136 | go  |
| `TestRestart` | internal/supervisor/supervisor_test.go:185 | go s.Run |
| `TestNoShortReadyBudget` | internal/supervisor/supervisor_test.go:255 | go s.Run |
| `TestStopOrder` | internal/supervisor/supervisor_test.go:294 | go s.Run |
| `TestSwitchModel` | internal/supervisor/supervisor_test.go:411 | go s.Run |
| `TestSwitchModelRollback` | internal/supervisor/supervisor_test.go:450 | go s.Run |
| `TestStopChild` | internal/supervisor/supervisor_test.go:481 | go s.Run |
| `TestChildLogPath` | internal/supervisor/supervisor_test.go:520 | go s.Run |
| `TestStatus` | internal/supervisor/supervisor_test.go:556 | go s.Run |
| `TestLaunchContextCancel` | internal/swarm/swarm_test.go:139 | go  |
| `TestFakeSlot` | internal/testkit/testkit_test.go:78 | go  |
| `TestSilenceThreshold` | internal/turn/safety_test.go:77 | go  |
| `TestSilenceThreshold` | internal/turn/safety_test.go:102 | go  |
| `TestSilenceThreshold` | internal/turn/safety_test.go:132 | go  |
| `streamScene` | internal/turn/stream.go:69 | go  |
| `(*gatedChunkSlot).Stream` | internal/webapi/handlers_chat_test.go:686 | go  |
| `TestTurnStream` | internal/webapi/handlers_chat_test.go:778 | go  |
| `(*Service).handleMcpReprocess` | internal/webapi/handlers_mcp.go:897 | go sv.startForgeQueue |
| `TestMcpForgeStop` | internal/webapi/handlers_mcp_test.go:903 | go  |
| `(*Service).restartTelegramChannel` | internal/webapi/handlers_settings.go:914 | go  |
| `(*Service).StartTelegram` | internal/webapi/tunnel.go:321 | go  |
| `(*Service).StartTelegram` | internal/webapi/tunnel.go:324 | go  |
| `(*Service).StartTelegram` | internal/webapi/tunnel.go:336 | go  |
| `(*TelegramBot).SubscribeNews` | internal/webapi/tunnel.go:674 | go  |
| `TestTelegramBotSubscribeNews` | internal/webapi/tunnel_test.go:428 | go  |
| `(*Hub).serveHTTP` | internal/webapi/ws.go:98 | go c.readLoop |

## mutex_lock (144)

| Function | File | Detail |
|----------|------|--------|
| `startTelegramBot` | cmd/tns65/main.go:70 | botMu.Lock |
| `run` | cmd/tns65/main.go:252 | botMu.Lock |
| `(*childRunner).switchModel` | cmd/tns65/main.go:337 | r.mu.Lock |
| `(*childRunner).stopChildByName` | cmd/tns65/main.go:357 | r.mu.Lock |
| `(*childRunner).status` | cmd/tns65/main.go:373 | r.mu.Lock |
| `(*childRunner).stop` | cmd/tns65/main.go:383 | r.mu.Lock |
| `(*PatternCache).Lookup` | internal/bank/bank.go:125 | c.mu.Lock |
| `(*PatternCache).Remember` | internal/bank/bank.go:137 | c.mu.Lock |
| `(*PatternCache).Known` | internal/bank/bank.go:148 | c.mu.Lock |
| `(*PatternCache).Hits` | internal/bank/bank.go:156 | c.mu.Lock |
| `(*PatternCache).Len` | internal/bank/bank.go:166 | c.mu.Lock |
| `(*countingEmbedder).Embed` | internal/birth/anchorbench_test.go:61 | e.mu.Lock |
| `(*countingEmbedder).Calls` | internal/birth/anchorbench_test.go:68 | e.mu.Lock |
| `Close` | internal/censor/censor.go:106 | checkersMu.Lock |
| `checkerFor` | internal/censor/censor.go:124 | checkersMu.Lock |
| `detectorFor` | internal/censor/refusal.go:100 | refusalMu.Lock |
| `(*Scheduler).AcquireWorkshop` | internal/core/sched.go:37 | s.mu.Lock |
| `(*Scheduler).AcquireWorkshop` | internal/core/sched.go:49 | s.mu.Lock |
| `(*Scheduler).BeginTurn` | internal/core/sched.go:60 | s.mu.Lock |
| `(*TurnGuard).End` | internal/core/sched.go:75 | g.s.mu.Lock |
| `(*Scheduler).WorkshopBusy` | internal/core/sched.go:86 | s.mu.Lock |
| `(*Scheduler).WorkshopWaiting` | internal/core/sched.go:93 | s.mu.Lock |
| `(*Run).Lemmatize` | internal/deepread/lemmas.go:68 | r.mu.Lock |
| `(*Run).Err` | internal/deepread/lemmas.go:98 | r.mu.Lock |
| `(*Run).Close` | internal/deepread/lemmas.go:105 | r.mu.Lock |
| `(*promptRecorder).Generate` | internal/deepread/run_test.go:291 | s.mu.Lock |
| `(*promptRecorder).snapshot` | internal/deepread/run_test.go:299 | s.mu.Lock |
| `New` | internal/journal/journal.go:55 | registryMu.Lock |
| `New` | internal/journal/journal.go:59 | l.mu.Lock |
| `(*Logger).Close` | internal/journal/journal.go:89 | registryMu.Lock |
| `(*Logger).Close` | internal/journal/journal.go:92 | l.mu.Lock |
| `(*Logger).Event` | internal/journal/journal.go:128 | l.mu.Lock |
| `(*Logger).OnEvent` | internal/journal/journal.go:182 | l.mu.Lock |
| `(*Client).Lemmatize` | internal/lemmarpc/client.go:85 | c.mu.Lock |
| `(*Client).Lemmatize` | internal/lemmarpc/client.go:110 | c.mu.Lock |
| `(*Client).Lemmatize` | internal/lemmarpc/client.go:118 | c.mu.Lock |
| `(*Client).Lemmatize` | internal/lemmarpc/client.go:130 | c.mu.Lock |
| `(*Client).Close` | internal/lemmarpc/client.go:146 | c.mu.Lock |
| `(*Client).handleReadError` | internal/lemmarpc/client.go:199 | c.mu.Lock |
| `(*Client).writeFailed` | internal/lemmarpc/client.go:240 | c.mu.Lock |
| `(*Client).pump` | internal/lemmarpc/client.go:260 | c.mu.Lock |
| `(*Client).pump` | internal/lemmarpc/client.go:269 | c.mu.Lock |
| `Save` | internal/library/library.go:99 | manifestMu.Lock |
| `Update` | internal/library/library.go:124 | manifestMu.Lock |
| `Import` | internal/library/library.go:148 | manifestMu.Lock |
| `Delete` | internal/library/library.go:183 | manifestMu.Lock |
| `(*progressTracker).add` | internal/models/fetch.go:489 | p.mu.Lock |
| `(*fetchServer).ServeHTTP` | internal/models/fetch_test.go:49 | s.mu.Lock |
| `(*fetchServer).rangeHeaders` | internal/models/fetch_test.go:80 | s.mu.Lock |
| `(*OpenAIClient).LimitRemaining` | internal/models/openai.go:75 | c.mu.Lock |
| `(*OpenAIClient).setLimit` | internal/models/openai.go:81 | c.mu.Lock |
| `(*ProviderClient).LimitRemaining` | internal/models/provider.go:229 | c.mu.Lock |
| `(*ProviderClient).setLimit` | internal/models/provider.go:235 | c.mu.Lock |
| `(*Budget).ScoutSpend` | internal/paganel/corridor.go:221 | b.mu.Lock |
| `(*Budget).BuildSpend` | internal/paganel/corridor.go:233 | b.mu.Lock |
| `(*Budget).ScoutSpent` | internal/paganel/corridor.go:244 | b.mu.Lock |
| `(*Budget).BuildSpent` | internal/paganel/corridor.go:251 | b.mu.Lock |
| `(*DeepScout).Spent` | internal/paganel/deep_scout.go:85 | s.mu.Lock |
| `(*DeepScout).takeBudget` | internal/paganel/deep_scout.go:122 | s.mu.Lock |
| `(*Router).candidates` | internal/providerroute/router.go:144 | r.mu.Lock |
| `(*Router).delivered` | internal/providerroute/router.go:181 | r.mu.Lock |
| `(*Router).markFailure` | internal/providerroute/router.go:190 | r.mu.Lock |
| `(*Router).client` | internal/providerroute/router.go:206 | r.mu.Lock |
| `(*fakeClient).StreamParams` | internal/providerroute/router_test.go:54 | f.mu.Lock |
| `(*fakeClient).callCount` | internal/providerroute/router_test.go:74 | f.mu.Lock |
| `(*fakeClient).lastParams` | internal/providerroute/router_test.go:81 | f.mu.Lock |
| `(*RoutedProseSlot).ProviderName` | internal/providerroute/slot.go:86 | s.mu.Lock |
| `(*RoutedProseSlot).LimitRemaining` | internal/providerroute/slot.go:94 | s.mu.Lock |
| `(*RoutedProseSlot).setMeta` | internal/providerroute/slot.go:100 | s.mu.Lock |
| `(*child).terminate` | internal/supervisor/child.go:225 | c.mu.Lock |
| `(*child).setProc` | internal/supervisor/child.go:249 | c.mu.Lock |
| `(*child).snapshot` | internal/supervisor/child.go:258 | c.mu.Lock |
| `(*Supervisor).Run` | internal/supervisor/supervisor.go:123 | s.mu.Lock |
| `(*Supervisor).Stop` | internal/supervisor/supervisor.go:146 | s.mu.Lock |
| `(*fakeClock).Now` | internal/supervisor/supervisor_test.go:33 | c.mu.Lock |
| `(*fakeClock).After` | internal/supervisor/supervisor_test.go:39 | c.mu.Lock |
| `(*fakeRunner).Start` | internal/supervisor/supervisor_test.go:102 | r.mu.Lock |
| `(*fakeRunner).lastArgs` | internal/supervisor/supervisor_test.go:113 | r.mu.Lock |
| `(*fakeRunner).recordStop` | internal/supervisor/supervisor_test.go:122 | r.mu.Lock |
| `(*fakeRunner).startCount` | internal/supervisor/supervisor_test.go:128 | r.mu.Lock |
| `(*fakeRunner).stopOrder` | internal/supervisor/supervisor_test.go:134 | r.mu.Lock |
| `TestRestart` | internal/supervisor/supervisor_test.go:173 | mu.Lock |
| `TestRestart` | internal/supervisor/supervisor_test.go:189 | mu.Lock |
| `TestNoShortReadyBudget` | internal/supervisor/supervisor_test.go:224 | mu.Lock |
| `TestNoShortReadyBudget` | internal/supervisor/supervisor_test.go:246 | mu.Lock |
| `TestNoShortReadyBudget` | internal/supervisor/supervisor_test.go:259 | mu.Lock |
| `TestNoShortReadyBudget` | internal/supervisor/supervisor_test.go:264 | mu.Lock |
| `TestChildLogPath` | internal/supervisor/supervisor_test.go:523 | runner.mu.Lock |
| `(*Clock).Now` | internal/testkit/clock.go:31 | c.mu.Lock |
| `(*Clock).Advance` | internal/testkit/clock.go:41 | c.mu.Lock |
| `(*Clock).After` | internal/testkit/clock.go:57 | c.mu.Lock |
| `(*Clock).PendingTimers` | internal/testkit/clock.go:68 | c.mu.Lock |
| `(*FakeEmbed).Embed` | internal/testkit/fakeembed.go:27 | e.mu.Lock |
| `(*FakeEmbed).Calls` | internal/testkit/fakeembed.go:35 | e.mu.Lock |
| `(*FakeSlot).SetResponse` | internal/testkit/fakeslot.go:33 | s.mu.Lock |
| `(*FakeSlot).SetDelay` | internal/testkit/fakeslot.go:41 | s.mu.Lock |
| `(*FakeSlot).SetClock` | internal/testkit/fakeslot.go:48 | s.mu.Lock |
| `(*FakeSlot).FailWith` | internal/testkit/fakeslot.go:55 | s.mu.Lock |
| `(*FakeSlot).Calls` | internal/testkit/fakeslot.go:62 | s.mu.Lock |
| `(*FakeSlot).SetCallLimit` | internal/testkit/fakeslot.go:70 | s.mu.Lock |
| `(*FakeSlot).Generate` | internal/testkit/fakeslot.go:78 | s.mu.Lock |
| `(*SlotSpy).Generate` | internal/testkit/slotspy.go:33 | s.mu.Lock |
| `(*SlotSpy).Generate` | internal/testkit/slotspy.go:39 | s.mu.Lock |
| `(*SlotSpy).Calls` | internal/testkit/slotspy.go:48 | s.mu.Lock |
| `(*SlotSpy).Timeouts` | internal/testkit/slotspy.go:55 | s.mu.Lock |
| `(*runawayClock).Now` | internal/turn/composition_test.go:283 | c.mu.Lock |
| `(*fakeProseSlot).Stream` | internal/turn/safety_test.go:25 | s.mu.Lock |
| `(*fakeProseSlot).lastPrompt` | internal/turn/safety_test.go:35 | s.mu.Lock |
| `(*countingEmbedder).Embed` | internal/webapi/handlers_chat_test.go:878 | e.mu.Lock |
| `(*countingEmbedder).Calls` | internal/webapi/handlers_chat_test.go:885 | e.mu.Lock |
| `(*Service).beginForge` | internal/webapi/handlers_mcp.go:75 | sv.activeForge.mu.Lock |
| `(*Service).endForge` | internal/webapi/handlers_mcp.go:87 | sv.activeForge.mu.Lock |
| `(*Service).stopForge` | internal/webapi/handlers_mcp.go:100 | sv.activeForge.mu.Lock |
| `newChildEmbedder` | internal/webapi/handlers_settings_test.go:1294 | fe.mu.Lock |
| `newCaptureServer` | internal/webapi/telegram_commands_test.go:28 | cs.mu.Lock |
| `(*captureServer).requests` | internal/webapi/telegram_commands_test.go:41 | cs.mu.Lock |
| `(*Hub).Close` | internal/webapi/ws.go:48 | h.mu.Lock |
| `(*Hub).Broadcast` | internal/webapi/ws.go:61 | h.mu.Lock |
| `(*Hub).add` | internal/webapi/ws.go:73 | h.mu.Lock |
| `(*Hub).remove` | internal/webapi/ws.go:79 | h.mu.Lock |
| `(*client).setTopics` | internal/webapi/ws.go:167 | c.mu.Lock |
| `(*client).send` | internal/webapi/ws.go:177 | c.mu.Lock |
| `(*client).writeFrame` | internal/webapi/ws.go:200 | c.mu.Lock |
| `(*birthSlot).Generate` | internal/workshop/birth_orders_test.go:32 | s.mu.Lock |
| `(*birthSlot).prompt` | internal/workshop/birth_orders_test.go:45 | s.mu.Lock |
| `(*bookMapProvider).requestBody` | internal/workshop/bookmap_route_test.go:37 | p.mu.Lock |
| `newBookMapProvider` | internal/workshop/bookmap_route_test.go:50 | p.mu.Lock |
| `(*roleCountingSlot).Generate` | internal/workshop/editor_queue_test.go:24 | s.mu.Lock |
| `(*roleCountingSlot).roleCalls` | internal/workshop/editor_queue_test.go:31 | s.mu.Lock |
| `(*PauseTimer).SetLastActive` | internal/workshop/pause.go:62 | t.mu.Lock |
| `(*PauseTimer).MarkActive` | internal/workshop/pause.go:76 | t.mu.Lock |
| `(*PauseTimer).Silence` | internal/workshop/pause.go:88 | t.mu.Lock |
| `(*recordSlot).Generate` | internal/workshop/pause_test.go:134 | s.mu.Lock |
| `(*recordSlot).Generate` | internal/workshop/pause_test.go:146 | s.mu.Lock |
| `(*promptSlot).SetResponse` | internal/workshop/prompt_json_test.go:31 | s.mu.Lock |
| `(*promptSlot).Generate` | internal/workshop/prompt_json_test.go:38 | s.mu.Lock |
| `(*promptSlot).Calls` | internal/workshop/prompt_json_test.go:47 | s.mu.Lock |
| `(*promptSlot).LastPrompt` | internal/workshop/prompt_json_test.go:54 | s.mu.Lock |
| `(*SlotRecorder).count` | internal/workshop/recorder.go:69 | r.mu.Lock |
| `(*SlotRecorder).Stats` | internal/workshop/recorder.go:86 | r.mu.Lock |
| `(*Scheduler).SetSedimentRunner` | internal/workshop/scheduler.go:88 | s.mu.Lock |
| `(*Scheduler).SetOrderRunners` | internal/workshop/scheduler.go:96 | s.mu.Lock |
| `(*Scheduler).executor` | internal/workshop/scheduler.go:255 | s.mu.Lock |
| `(*Scheduler).executor` | internal/workshop/scheduler.go:270 | s.mu.Lock |

## mutex_unlock (153)

| Function | File | Detail |
|----------|------|--------|
| `startTelegramBot` | cmd/tns65/main.go:75 | botMu.Unlock |
| `run` | cmd/tns65/main.go:253 | botMu.Unlock |
| `(*childRunner).switchModel` | cmd/tns65/main.go:338 | r.mu.Unlock |
| `(*childRunner).stopChildByName` | cmd/tns65/main.go:361 | r.mu.Unlock |
| `(*childRunner).stopChildByName` | cmd/tns65/main.go:366 | r.mu.Unlock |
| `(*childRunner).status` | cmd/tns65/main.go:374 | r.mu.Unlock |
| `(*childRunner).stop` | cmd/tns65/main.go:385 | r.mu.Unlock |
| `(*PatternCache).Lookup` | internal/bank/bank.go:126 | c.mu.Unlock |
| `(*PatternCache).Remember` | internal/bank/bank.go:138 | c.mu.Unlock |
| `(*PatternCache).Known` | internal/bank/bank.go:149 | c.mu.Unlock |
| `(*PatternCache).Hits` | internal/bank/bank.go:157 | c.mu.Unlock |
| `(*PatternCache).Len` | internal/bank/bank.go:167 | c.mu.Unlock |
| `(*countingEmbedder).Embed` | internal/birth/anchorbench_test.go:63 | e.mu.Unlock |
| `(*countingEmbedder).Calls` | internal/birth/anchorbench_test.go:69 | e.mu.Unlock |
| `Close` | internal/censor/censor.go:107 | checkersMu.Unlock |
| `checkerFor` | internal/censor/censor.go:125 | checkersMu.Unlock |
| `detectorFor` | internal/censor/refusal.go:101 | refusalMu.Unlock |
| `(*Scheduler).AcquireWorkshop` | internal/core/sched.go:44 | s.mu.Unlock |
| `(*Scheduler).AcquireWorkshop` | internal/core/sched.go:52 | s.mu.Unlock |
| `(*Scheduler).BeginTurn` | internal/core/sched.go:62 | s.mu.Unlock |
| `(*TurnGuard).End` | internal/core/sched.go:80 | g.s.mu.Unlock |
| `(*Scheduler).WorkshopBusy` | internal/core/sched.go:87 | s.mu.Unlock |
| `(*Scheduler).WorkshopWaiting` | internal/core/sched.go:94 | s.mu.Unlock |
| `(*Run).Lemmatize` | internal/deepread/lemmas.go:69 | r.mu.Unlock |
| `(*Run).Err` | internal/deepread/lemmas.go:99 | r.mu.Unlock |
| `(*Run).Close` | internal/deepread/lemmas.go:106 | r.mu.Unlock |
| `(*promptRecorder).Generate` | internal/deepread/run_test.go:293 | s.mu.Unlock |
| `(*promptRecorder).snapshot` | internal/deepread/run_test.go:300 | s.mu.Unlock |
| `New` | internal/journal/journal.go:56 | registryMu.Unlock |
| `New` | internal/journal/journal.go:61 | l.mu.Unlock |
| `(*Logger).Close` | internal/journal/journal.go:90 | registryMu.Unlock |
| `(*Logger).Close` | internal/journal/journal.go:93 | l.mu.Unlock |
| `(*Logger).Event` | internal/journal/journal.go:130 | l.mu.Unlock |
| `(*Logger).Event` | internal/journal/journal.go:146 | l.mu.Unlock |
| `(*Logger).Event` | internal/journal/journal.go:157 | l.mu.Unlock |
| `(*Logger).Event` | internal/journal/journal.go:165 | l.mu.Unlock |
| `(*Logger).OnEvent` | internal/journal/journal.go:184 | l.mu.Unlock |
| `(*Client).Lemmatize` | internal/lemmarpc/client.go:89 | c.mu.Unlock |
| `(*Client).Lemmatize` | internal/lemmarpc/client.go:103 | c.mu.Unlock |
| `(*Client).Lemmatize` | internal/lemmarpc/client.go:112 | c.mu.Unlock |
| `(*Client).Lemmatize` | internal/lemmarpc/client.go:121 | c.mu.Unlock |
| `(*Client).Lemmatize` | internal/lemmarpc/client.go:139 | c.mu.Unlock |
| `(*Client).Close` | internal/lemmarpc/client.go:147 | c.mu.Unlock |
| `(*Client).handleReadError` | internal/lemmarpc/client.go:202 | c.mu.Unlock |
| `(*Client).writeFailed` | internal/lemmarpc/client.go:241 | c.mu.Unlock |
| `(*Client).pump` | internal/lemmarpc/client.go:265 | c.mu.Unlock |
| `(*Client).pump` | internal/lemmarpc/client.go:274 | c.mu.Unlock |
| `Save` | internal/library/library.go:100 | manifestMu.Unlock |
| `Update` | internal/library/library.go:125 | manifestMu.Unlock |
| `Import` | internal/library/library.go:149 | manifestMu.Unlock |
| `Delete` | internal/library/library.go:184 | manifestMu.Unlock |
| `(*progressTracker).add` | internal/models/fetch.go:491 | p.mu.Unlock |
| `(*progressTracker).add` | internal/models/fetch.go:495 | p.mu.Unlock |
| `(*fetchServer).ServeHTTP` | internal/models/fetch_test.go:51 | s.mu.Unlock |
| `(*fetchServer).rangeHeaders` | internal/models/fetch_test.go:81 | s.mu.Unlock |
| `(*OpenAIClient).LimitRemaining` | internal/models/openai.go:76 | c.mu.Unlock |
| `(*OpenAIClient).setLimit` | internal/models/openai.go:83 | c.mu.Unlock |
| `(*ProviderClient).LimitRemaining` | internal/models/provider.go:230 | c.mu.Unlock |
| `(*ProviderClient).setLimit` | internal/models/provider.go:237 | c.mu.Unlock |
| `(*Budget).ScoutSpend` | internal/paganel/corridor.go:222 | b.mu.Unlock |
| `(*Budget).BuildSpend` | internal/paganel/corridor.go:234 | b.mu.Unlock |
| `(*Budget).ScoutSpent` | internal/paganel/corridor.go:245 | b.mu.Unlock |
| `(*Budget).BuildSpent` | internal/paganel/corridor.go:252 | b.mu.Unlock |
| `(*DeepScout).Spent` | internal/paganel/deep_scout.go:86 | s.mu.Unlock |
| `(*DeepScout).takeBudget` | internal/paganel/deep_scout.go:123 | s.mu.Unlock |
| `(*Router).candidates` | internal/providerroute/router.go:145 | r.mu.Unlock |
| `(*Router).delivered` | internal/providerroute/router.go:183 | r.mu.Unlock |
| `(*Router).markFailure` | internal/providerroute/router.go:191 | r.mu.Unlock |
| `(*Router).client` | internal/providerroute/router.go:207 | r.mu.Unlock |
| `(*fakeClient).StreamParams` | internal/providerroute/router_test.go:58 | f.mu.Unlock |
| `(*fakeClient).callCount` | internal/providerroute/router_test.go:75 | f.mu.Unlock |
| `(*fakeClient).lastParams` | internal/providerroute/router_test.go:82 | f.mu.Unlock |
| `(*RoutedProseSlot).ProviderName` | internal/providerroute/slot.go:87 | s.mu.Unlock |
| `(*RoutedProseSlot).LimitRemaining` | internal/providerroute/slot.go:95 | s.mu.Unlock |
| `(*RoutedProseSlot).setMeta` | internal/providerroute/slot.go:103 | s.mu.Unlock |
| `(*child).terminate` | internal/supervisor/child.go:227 | c.mu.Unlock |
| `(*child).setProc` | internal/supervisor/child.go:251 | c.mu.Unlock |
| `(*child).snapshot` | internal/supervisor/child.go:260 | c.mu.Unlock |
| `(*Supervisor).Run` | internal/supervisor/supervisor.go:125 | s.mu.Unlock |
| `(*Supervisor).Run` | internal/supervisor/supervisor.go:132 | s.mu.Unlock |
| `(*Supervisor).Stop` | internal/supervisor/supervisor.go:148 | s.mu.Unlock |
| `(*Supervisor).Stop` | internal/supervisor/supervisor.go:154 | s.mu.Unlock |
| `(*fakeClock).Now` | internal/supervisor/supervisor_test.go:34 | c.mu.Unlock |
| `(*fakeClock).After` | internal/supervisor/supervisor_test.go:42 | c.mu.Unlock |
| `(*fakeRunner).Start` | internal/supervisor/supervisor_test.go:107 | r.mu.Unlock |
| `(*fakeRunner).lastArgs` | internal/supervisor/supervisor_test.go:114 | r.mu.Unlock |
| `(*fakeRunner).recordStop` | internal/supervisor/supervisor_test.go:124 | r.mu.Unlock |
| `(*fakeRunner).startCount` | internal/supervisor/supervisor_test.go:129 | r.mu.Unlock |
| `(*fakeRunner).stopOrder` | internal/supervisor/supervisor_test.go:135 | r.mu.Unlock |
| `TestRestart` | internal/supervisor/supervisor_test.go:175 | mu.Unlock |
| `TestRestart` | internal/supervisor/supervisor_test.go:191 | mu.Unlock |
| `TestNoShortReadyBudget` | internal/supervisor/supervisor_test.go:226 | mu.Unlock |
| `TestNoShortReadyBudget` | internal/supervisor/supervisor_test.go:247 | mu.Unlock |
| `TestNoShortReadyBudget` | internal/supervisor/supervisor_test.go:260 | mu.Unlock |
| `TestNoShortReadyBudget` | internal/supervisor/supervisor_test.go:266 | mu.Unlock |
| `TestChildLogPath` | internal/supervisor/supervisor_test.go:525 | runner.mu.Unlock |
| `(*Clock).Now` | internal/testkit/clock.go:32 | c.mu.Unlock |
| `(*Clock).Advance` | internal/testkit/clock.go:42 | c.mu.Unlock |
| `(*Clock).After` | internal/testkit/clock.go:58 | c.mu.Unlock |
| `(*Clock).PendingTimers` | internal/testkit/clock.go:69 | c.mu.Unlock |
| `(*FakeEmbed).Embed` | internal/testkit/fakeembed.go:29 | e.mu.Unlock |
| `(*FakeEmbed).Calls` | internal/testkit/fakeembed.go:36 | e.mu.Unlock |
| `(*FakeSlot).SetResponse` | internal/testkit/fakeslot.go:34 | s.mu.Unlock |
| `(*FakeSlot).SetDelay` | internal/testkit/fakeslot.go:42 | s.mu.Unlock |
| `(*FakeSlot).SetClock` | internal/testkit/fakeslot.go:49 | s.mu.Unlock |
| `(*FakeSlot).FailWith` | internal/testkit/fakeslot.go:56 | s.mu.Unlock |
| `(*FakeSlot).Calls` | internal/testkit/fakeslot.go:63 | s.mu.Unlock |
| `(*FakeSlot).SetCallLimit` | internal/testkit/fakeslot.go:71 | s.mu.Unlock |
| `(*FakeSlot).Generate` | internal/testkit/fakeslot.go:81 | s.mu.Unlock |
| `(*FakeSlot).Generate` | internal/testkit/fakeslot.go:91 | s.mu.Unlock |
| `(*SlotSpy).Generate` | internal/testkit/slotspy.go:35 | s.mu.Unlock |
| `(*SlotSpy).Generate` | internal/testkit/slotspy.go:41 | s.mu.Unlock |
| `(*SlotSpy).Calls` | internal/testkit/slotspy.go:49 | s.mu.Unlock |
| `(*SlotSpy).Timeouts` | internal/testkit/slotspy.go:56 | s.mu.Unlock |
| `(*runawayClock).Now` | internal/turn/composition_test.go:284 | c.mu.Unlock |
| `(*fakeProseSlot).Stream` | internal/turn/safety_test.go:27 | s.mu.Unlock |
| `(*fakeProseSlot).lastPrompt` | internal/turn/safety_test.go:36 | s.mu.Unlock |
| `(*countingEmbedder).Embed` | internal/webapi/handlers_chat_test.go:880 | e.mu.Unlock |
| `(*countingEmbedder).Calls` | internal/webapi/handlers_chat_test.go:886 | e.mu.Unlock |
| `(*Service).beginForge` | internal/webapi/handlers_mcp.go:76 | sv.activeForge.mu.Unlock |
| `(*Service).endForge` | internal/webapi/handlers_mcp.go:91 | sv.activeForge.mu.Unlock |
| `(*Service).stopForge` | internal/webapi/handlers_mcp.go:103 | sv.activeForge.mu.Unlock |
| `newChildEmbedder` | internal/webapi/handlers_settings_test.go:1297 | fe.mu.Unlock |
| `newCaptureServer` | internal/webapi/telegram_commands_test.go:30 | cs.mu.Unlock |
| `(*captureServer).requests` | internal/webapi/telegram_commands_test.go:42 | cs.mu.Unlock |
| `(*Hub).Close` | internal/webapi/ws.go:53 | h.mu.Unlock |
| `(*Hub).Broadcast` | internal/webapi/ws.go:66 | h.mu.Unlock |
| `(*Hub).add` | internal/webapi/ws.go:75 | h.mu.Unlock |
| `(*Hub).remove` | internal/webapi/ws.go:81 | h.mu.Unlock |
| `(*client).setTopics` | internal/webapi/ws.go:172 | c.mu.Unlock |
| `(*client).send` | internal/webapi/ws.go:178 | c.mu.Unlock |
| `(*client).writeFrame` | internal/webapi/ws.go:201 | c.mu.Unlock |
| `(*birthSlot).Generate` | internal/workshop/birth_orders_test.go:33 | s.mu.Unlock |
| `(*birthSlot).prompt` | internal/workshop/birth_orders_test.go:46 | s.mu.Unlock |
| `(*bookMapProvider).requestBody` | internal/workshop/bookmap_route_test.go:38 | p.mu.Unlock |
| `newBookMapProvider` | internal/workshop/bookmap_route_test.go:52 | p.mu.Unlock |
| `(*roleCountingSlot).Generate` | internal/workshop/editor_queue_test.go:26 | s.mu.Unlock |
| `(*roleCountingSlot).roleCalls` | internal/workshop/editor_queue_test.go:32 | s.mu.Unlock |
| `(*PauseTimer).SetLastActive` | internal/workshop/pause.go:63 | t.mu.Unlock |
| `(*PauseTimer).MarkActive` | internal/workshop/pause.go:77 | t.mu.Unlock |
| `(*PauseTimer).Silence` | internal/workshop/pause.go:89 | t.mu.Unlock |
| `(*recordSlot).Generate` | internal/workshop/pause_test.go:140 | s.mu.Unlock |
| `(*recordSlot).Generate` | internal/workshop/pause_test.go:148 | s.mu.Unlock |
| `(*promptSlot).SetResponse` | internal/workshop/prompt_json_test.go:32 | s.mu.Unlock |
| `(*promptSlot).Generate` | internal/workshop/prompt_json_test.go:39 | s.mu.Unlock |
| `(*promptSlot).Calls` | internal/workshop/prompt_json_test.go:48 | s.mu.Unlock |
| `(*promptSlot).LastPrompt` | internal/workshop/prompt_json_test.go:55 | s.mu.Unlock |
| `(*SlotRecorder).count` | internal/workshop/recorder.go:77 | r.mu.Unlock |
| `(*SlotRecorder).Stats` | internal/workshop/recorder.go:87 | r.mu.Unlock |
| `(*Scheduler).SetSedimentRunner` | internal/workshop/scheduler.go:89 | s.mu.Unlock |
| `(*Scheduler).SetOrderRunners` | internal/workshop/scheduler.go:97 | s.mu.Unlock |
| `(*Scheduler).executor` | internal/workshop/scheduler.go:257 | s.mu.Unlock |
| `(*Scheduler).executor` | internal/workshop/scheduler.go:273 | s.mu.Unlock |

## once_do (11)

| Function | File | Detail |
|----------|------|--------|
| `LoadData` | internal/birth/ancketa.go:82 | dataOnce.Do |
| `(*Scheduler).AcquireWorkshop` | internal/core/sched.go:48 | once.Do |
| `(*TurnGuard).End` | internal/core/sched.go:74 | g.once.Do |
| `(*child).markReady` | internal/supervisor/child.go:195 | c.readyOnce.Do |
| `(*child).stop` | internal/supervisor/child.go:236 | c.stopOnce.Do |
| `(*execProcess).Stop` | internal/supervisor/child.go:336 | p.stopOnce.Do |
| `(*fakeProcess).Stop` | internal/supervisor/supervisor_test.go:71 | p.stopOnce.Do |
| `TestSourceReprocess` | internal/webapi/handlers_mcp_test.go:1006 | releaseOnce.Do |
| `TestSourceReprocess` | internal/webapi/handlers_mcp_test.go:1143 | releaseOnce.Do |
| `censorForRating` | internal/workshop/censor_profile.go:144 | rating16Once.Do |
| `censorForRating` | internal/workshop/censor_profile.go:147 | rating21Once.Do |

## rwmutex_lock (24)

| Function | File | Detail |
|----------|------|--------|
| `SetWakeConfig` | internal/book/config_sections.go:67 | configMu.Lock |
| `SetDeepReadConfig` | internal/book/config_sections.go:74 | configMu.Lock |
| `ActiveWakeConfig` | internal/book/config_sections.go:81 | configMu.RLock |
| `ActiveDeepReadConfig` | internal/book/config_sections.go:88 | configMu.RLock |
| `SetConfig` | internal/llmparams/llmparams.go:194 | mu.Lock |
| `SetRoleConfigs` | internal/llmparams/llmparams.go:201 | mu.Lock |
| `Prompts` | internal/llmparams/llmparams.go:209 | mu.RLock |
| `Params` | internal/llmparams/llmparams.go:216 | mu.RLock |
| `Timeout` | internal/llmparams/llmparams.go:229 | mu.RLock |
| `Load` | internal/netgate/gate.go:95 | defaultGate.mu.Lock |
| `SetLogger` | internal/netgate/gate.go:103 | defaultGate.mu.Lock |
| `(*gate).client` | internal/netgate/gate.go:134 | g.mu.RLock |
| `SetLogger` | internal/paganel/config_sections.go:25 | logMu.Lock |
| `loggerOf` | internal/paganel/config_sections.go:32 | logMu.RLock |
| `Set` | internal/prompts/prompts.go:71 | mu.Lock |
| `Text` | internal/prompts/prompts.go:83 | mu.RLock |
| `ForRole` | internal/prompts/prompts.go:108 | mu.RLock |
| `SetLemmatizer` | internal/workshop/editcensor.go:35 | editLemMu.Lock |
| `editLemmatizer` | internal/workshop/editcensor.go:42 | editLemMu.RLock |
| `SetDeps` | internal/workshop/queue.go:136 | depsMu.Lock |
| `updateDeps` | internal/workshop/queue.go:143 | depsMu.Lock |
| `snapshotDeps` | internal/workshop/queue.go:150 | depsMu.RLock |
| `SetFallbackSlot` | internal/workshop/scheduler.go:239 | fallbackMu.Lock |
| `currentFallbackSlot` | internal/workshop/scheduler.go:246 | fallbackMu.RLock |

## rwmutex_unlock (24)

| Function | File | Detail |
|----------|------|--------|
| `SetWakeConfig` | internal/book/config_sections.go:69 | configMu.Unlock |
| `SetDeepReadConfig` | internal/book/config_sections.go:76 | configMu.Unlock |
| `ActiveWakeConfig` | internal/book/config_sections.go:82 | configMu.RUnlock |
| `ActiveDeepReadConfig` | internal/book/config_sections.go:89 | configMu.RUnlock |
| `SetConfig` | internal/llmparams/llmparams.go:196 | mu.Unlock |
| `SetRoleConfigs` | internal/llmparams/llmparams.go:203 | mu.Unlock |
| `Prompts` | internal/llmparams/llmparams.go:210 | mu.RUnlock |
| `Params` | internal/llmparams/llmparams.go:219 | mu.RUnlock |
| `Timeout` | internal/llmparams/llmparams.go:230 | mu.RUnlock |
| `Load` | internal/netgate/gate.go:97 | defaultGate.mu.Unlock |
| `SetLogger` | internal/netgate/gate.go:105 | defaultGate.mu.Unlock |
| `(*gate).client` | internal/netgate/gate.go:137 | g.mu.RUnlock |
| `SetLogger` | internal/paganel/config_sections.go:26 | logMu.Unlock |
| `loggerOf` | internal/paganel/config_sections.go:33 | logMu.RUnlock |
| `Set` | internal/prompts/prompts.go:72 | mu.Unlock |
| `Text` | internal/prompts/prompts.go:84 | mu.RUnlock |
| `ForRole` | internal/prompts/prompts.go:110 | mu.RUnlock |
| `SetLemmatizer` | internal/workshop/editcensor.go:36 | editLemMu.Unlock |
| `editLemmatizer` | internal/workshop/editcensor.go:43 | editLemMu.RUnlock |
| `SetDeps` | internal/workshop/queue.go:138 | depsMu.Unlock |
| `updateDeps` | internal/workshop/queue.go:145 | depsMu.Unlock |
| `snapshotDeps` | internal/workshop/queue.go:151 | depsMu.RUnlock |
| `SetFallbackSlot` | internal/workshop/scheduler.go:241 | fallbackMu.Unlock |
| `currentFallbackSlot` | internal/workshop/scheduler.go:247 | fallbackMu.RUnlock |

## waitgroup_add (5)

| Function | File | Detail |
|----------|------|--------|
| `TestRunPipelinePromptTables` | internal/deepread/run_test.go:364 | wg.Add |
| `TestConcurrentImportKeepsAll` | internal/library/library_test.go:138 | wg.Add |
| `DownloadFile` | internal/models/fetch.go:182 | wg.Add |
| `TestTablesIsolated` | internal/prompts/prompts_test.go:126 | wg.Add |
| `(*Supervisor).Run` | internal/supervisor/supervisor.go:134 | s.wg.Add |

## waitgroup_wait (5)

| Function | File | Detail |
|----------|------|--------|
| `TestRunPipelinePromptTables` | internal/deepread/run_test.go:372 | wg.Wait |
| `TestConcurrentImportKeepsAll` | internal/library/library_test.go:147 | wg.Wait |
| `DownloadFile` | internal/models/fetch.go:191 | wg.Wait |
| `TestTablesIsolated` | internal/prompts/prompts_test.go:138 | wg.Wait |
| `(*Supervisor).Stop` | internal/supervisor/supervisor.go:159 | s.wg.Wait |

