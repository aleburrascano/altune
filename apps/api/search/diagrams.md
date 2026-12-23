# search diagrams

Drawn from the code by `go run ./scripts/diagrams .` in `apps/api`. `apps/api/checks/diagrams.sh` fails when this file is stale.

## Outside

```mermaid
flowchart LR
  m_app["app"] -->|16| m_search["search"]
  m_search -->|27| m_platform_outbound["platform/outbound"]
  m_search -->|331| shared["shared"]
  m_search --> h_api_partner_spotify_com(["api-partner.spotify.com"])
  m_search --> h_api_v2_soundcloud_com(["api-v2.soundcloud.com"])
  m_search --> h_api_deezer_com(["api.deezer.com"])
  m_search --> h_api_discogs_com(["api.discogs.com"])
  m_search --> h_api_genius_com(["api.genius.com"])
  m_search --> h_api_music_apple_com(["api.music.apple.com"])
  m_search --> h_auth_deezer_com(["auth.deezer.com"])
  m_search --> h_clienttoken_spotify_com(["clienttoken.spotify.com"])
  m_search --> h_coverartarchive_org(["coverartarchive.org"])
  m_search --> h_itunes_apple_com(["itunes.apple.com"])
  m_search --> h_music_apple_com(["music.apple.com"])
  m_search --> h_music_youtube_com(["music.youtube.com"])
  m_search --> h_musicbrainz_org(["musicbrainz.org"])
  m_search --> h_open_spotify_com(["open.spotify.com"])
  m_search --> h_pipe_deezer_com(["pipe.deezer.com"])
  m_search --> h_sheets_googleapis_com(["sheets.googleapis.com"])
  m_search --> h_soundcloud_com(["soundcloud.com"])
  m_search --> h_theaudiodb_com(["theaudiodb.com"])
  m_search --> h_webservice_fanart_tv(["webservice.fanart.tv"])
```

| Shared package | Import lines |
|---|---|
| apierror | 11 |
| apispec | 9 |
| background | 26 |
| clock | 56 |
| correlation | 3 |
| database | 6 |
| eventfields | 1 |
| expiringcache | 2 |
| httpserver | 12 |
| ids | 39 |
| logging | 43 |
| music | 72 |
| parallel | 8 |
| pipeline | 1 |
| random | 5 |
| redact | 15 |
| requestuser | 6 |
| resilience | 9 |
| telemetry | 7 |

## Inside

```mermaid
flowchart LR
  door["door"] -->|1| wiring["wiring"]
  door -->|1| shell["shell"]
  door -->|1| ports["ports"]
  door -->|1| core["core"]
  door -->|4| adapters["adapters (23)"]
  door -->|1| learning["learning"]
  wiring -->|5| shell
  wiring -->|4| ports
  wiring -->|6| core
  wiring -->|24| adapters
  wiring -->|4| learning
  shell -->|41| ports
  shell -->|61| core
  ports -->|2| core
  adapters -->|15| shell
  adapters -->|48| ports
  adapters -->|105| core
  contracttest["contracttest"] -->|8| ports
  contracttest -->|9| core
  contracttest -->|1| adapters
  learning -->|3| shell
  learning -->|4| ports
  learning -->|27| core
  learning -->|28| adapters
  test_door["test door"] -->|7| shell
  test_door -->|7| ports
  test_door -->|4| core
  test_door -->|9| adapters
```

| Port | Filled by |
|---|---|
| ports.ActivityFeed | memory.RecordingActivityFeed |
| ports.AlbumContentProvider | applemusic.AppleMusicAdapter, deezer.DeezerAdapter, itunes.ITunesAdapter, memory.AlbumContentProvider, memory.CountingAlbumTracksProvider, soundcloud.SoundCloudAPIAdapter, spotify.SpotifyAdapter |
| ports.ArtistCatalogTitles | memory.ArtistCatalogTitles |
| ports.ArtistContentProvider | applemusic.AppleMusicAdapter, deezer.DeezerAdapter, itunes.ITunesAdapter, memory.ArtistContentProvider, soundcloud.SoundCloudAPIAdapter, spotify.SpotifyAdapter |
| ports.ArtistIdentityResolver | musicbrainz.MusicBrainzAdapter |
| ports.ArtworkCache | cache.RedisArtworkCache, memory.FakeArtworkCache |
| ports.ArtworkLookup | coverartarchive.CoverArtArchiveIdentityResolver, coverartarchive.CoverArtArchiveResolver, deezer.DeezerAdapter, discogs.DiscogsAdapter, fanarttv.FanartTvArtworkLookup, genius.GeniusArtworkLookup, itunes.ITunesAdapter, memory.ArtworkLookup, soundcloud.SoundCloudAPIAdapter, spotify.SpotifyArtworkLookup, theaudiodb.Adapter, ytmusic.YouTubeMusicArtworkLookup |
| ports.ChartProvider | deezer.DeezerAdapter |
| ports.DeezerEnricher | deezer.DeezerAdapter, memory.DeezerEnricher |
| ports.DeezerEnrichmentCache | none |
| ports.DeletedUserDataEraser | persistence.PostgresEventStore, persistence.PostgresFavoritesRepository, persistence.PostgresSearchHistoryRepository |
| ports.DetailsProvider | musicbrainz.MusicBrainzAdapter |
| ports.DiscographyQualityReader | persistence.PostgresEventStore |
| ports.EnrichmentCache | cache.RedisEnrichmentCache |
| ports.EventQuery | memory.EventRepo, persistence.PostgresEventStore |
| ports.EventRetention | persistence.PostgresEventStore |
| ports.EventStore | memory.EventRepo, memory.FakeEventStore, memory.PanickingEventStore, persistence.PostgresEventStore |
| ports.FactFetcher | deezer.DeezerAlbumFacts, memory.FakeFetcher, musicbrainz.MusicBrainzRecordingFacts |
| ports.FactsReader | memory.FactsRepo, memory.FakeFacts, persistence.PostgresFactsRepository |
| ports.FactsWriter | memory.FactsRepo, memory.FakeFacts, persistence.PostgresFactsRepository |
| ports.FavoritesRepository | memory.FakeFavoritesRepo, memory.FavoritesRepo, persistence.PostgresFavoritesRepository |
| ports.FetchLane | memory.FakeLane |
| ports.GeniusSongCatalog | genius.SongCatalog, memory.GeniusSongCatalog |
| ports.HeldResultsCache | cache.RedisResultCache, memory.FakeResultCache |
| ports.HistoryEraser | memory.FakeHistoryEraser, memory.HistoryRepo, persistence.PostgresSearchHistoryRepository |
| ports.HistoryReader | memory.FakeHistoryReader, memory.HistoryRepo, persistence.PostgresSearchHistoryRepository |
| ports.HistoryWriter | memory.FakeHistoryWriter, memory.HistoryRepo, persistence.PostgresSearchHistoryRepository |
| ports.IdentityArtworkLookup | coverartarchive.CoverArtArchiveIdentityResolver, discogs.DiscogsAdapter, spotify.SpotifyArtworkLookup |
| ports.LiveCatalog | memory.LiveCatalog, ytmusic.LiveCatalog |
| ports.LyricsCache | none |
| ports.LyricsProvider | deezer.DeezerLyricsAdapter, memory.LyricsProvider |
| ports.MBIDIndex | cache.RedisEnrichmentCache |
| ports.ModelRegistry | memory.ModelRegistry, persistence.PostgresModelRegistry |
| ports.MusicBrainzDiscographyAnchor | musicbrainz.MusicBrainzAdapter |
| ports.OwnedTrackLister | none |
| ports.OwnershipReader | none |
| ports.ProviderResultCache | cache.RedisProviderResultCache |
| ports.RecordingsReader | persistence.PostgresFactsRepository |
| ports.RefitLane | none |
| ports.RelatedTracksProvider | memory.FakeRelatedProvider, soundcloud.SoundCloudAPIAdapter |
| ports.RelationshipQuerier | memory.CountingRelationshipQuerier, persistence.PostgresRelationshipQuerier |
| ports.ReleaseLister | none |
| ports.ResultCache | cache.RedisResultCache, memory.FakeResultCache |
| ports.SearchProvider | applemusic.AppleMusicAdapter, deezer.DeezerAdapter, memory.CountingProvider, memory.FakeProvider, memory.QueryFakeProvider, soundcloud.SoundCloudAPIAdapter, soundcloud.SoundCloudAdapter, spotify.SpotifyAdapter, theaudiodb.Adapter, ytmusic.YouTubeMusicAdapter |
| ports.SpellingHintsReader | cache.RedisVocabularyStore, memory.FakeVocabularyStore |
| ports.SpellingHintsStore | cache.RedisVocabularyStore, memory.FakeVocabularyStore |
| ports.SpellingHintsWriter | cache.RedisVocabularyStore, memory.FakeVocabularyStore |
| ports.TaggingArtworkLookup | artworkfallback.ChainedArtworkLookup, memory.ArtworkLookup |
| ports.TapReader | persistence.PostgresEventStore |
| ports.TrackNumberFiller | none |
| ports.TrackerIndexCache | cache.RedisTrackerIndexCache, fansheets.NoIndexCache |
| ports.TrackerSongs | fansheets.Client, memory.TrackerSongs |
| ports.TrainingStore | memory.TrainingStore, persistence.PostgresTrainingStore |
| ports.UnreleasedCache | cache.RedisUnreleasedCache |
| ports.UnreleasedStore | memory.UnreleasedStore, persistence.PostgresUnreleasedStore |

## Pipeline find.New

```mermaid
flowchart LR
  p0(( )) -->|"string"| p1["read"]
  p1 -->|"find.Query"| p2["ask"]
  p2 -->|"find.Answer"| p3["join"]
  p3 -->|"find.Copies"| p4["rank"]
  p4 -->|"find.Ranked"| p5["slate"]
  p5 -->|"find.Slate"| p6(( ))
```

| Step | Takes | Gives | Tests |
|---|---|---|---|
| read | string | find.Query | TestCharts_AreDeezerAloneEvenWithEveryKeyMissing, TestContent_EachSwitchedOnProviderServesItsJobs, TestDeps_MissingHandlesNamesTheTrackerWhenItIsAbsent, TestDeps_RefusesAProviderTimeoutThatCannotOutlastTheLongestRateLimitQueueWait, TestEnrichment_AsksArtworkProvidersInChainOrder, TestEnrichment_WithoutAMusicBrainzUserAgentAsksNoProvider, TestEveryJobAProviderLogsIsWiredToThatProvider, TestFeaturedArtists_AskMusicBrainzFirstWhenItIsOn, TestFeaturedArtists_WithoutMusicBrainzAskOnlyDeezer, TestFind_AFailedSourceIsAProviderError, TestFind_AMissingQueryIsQRequired, TestFind_AQueryOfOnlySpacesIsQRequired, TestFind_AQueryOfTwoHundredAndOneCharactersIsAnInvalidParam, TestFind_ARefusedSourceIsAProviderRateLimit, TestFind_ASearchOverTheUsersLimitIsRateLimited, TestFind_ATimedOutSourceIsAProviderTimeoutNotAnEmptyAnswer, TestFind_AnswersTheTopResultAndASectionPerKindForATypedQuery, TestFind_NothingFoundIsAnEmptyAnswerNotAnError, TestNew_AfterARollbackItServesTheEarlierVersion, TestNew_LogsOneLinePerProviderForAProdLikeConfig, TestNew_LogsTheSearchOptionsForAProdLikeConfig, TestNew_LogsWhichKeyEachKeyedProviderIsMissing, TestNew_NamesOnlyTheHandleThatIsMissing, TestNew_RankingReplayWiringServesOnlyTheEmbeddedModels, TestNew_RefusesAMissingCatalog, TestNew_RefusesDepsWithoutTheHandlesItNeeds, TestNew_RefusesRateLimitsThatAreNotComplete, TestNew_ServesTheModelsTheRegistryPointsAt, TestNew_WithEveryKeySetDiscogsServesArtwork, TestProviderCalls_UseTheProviderTimeoutAndChartsTheChartTimeout, TestRankingOnlySearch_AsksTheSameSearchersAsTheServingSearch, TestRankingOnlySearch_RanksWithoutDeadlineArtworkResultCachesOrRecording, TestRankingOnlySearch_WithoutRedisKeepsOnlyTheHistory, TestRecordings_AreMusicBrainzAndAbsentWithoutIt, TestSearchSettings_EachSwitchAddsItsOptionOnlyWhenOn, TestSearchSettings_ProviderResultsAreCachedForTheConfiguredTTL, TestSearch_ActivityHearsOfEachStoredSearch, TestSearch_AsksTheProvidersInTableOrder, TestSearch_NeverAsksMusicBrainzEvenWithItsUserAgentSet, TestSearch_SoundCloudFallsBackToYtDlpWhenItsAPIFails, TestSearch_WithRedisARepeatedSearchDoesNotAskAProviderThatAnswered, TestSearch_WithRedisFillsMissingArtworkThroughTheChain, TestSearch_WithoutADatabaseOrRedisStillAnswers, TestUnreleasedRefresh_OnlyAStoreBackedServiceNeedsRefreshing, TestUnreleasedRefresh_WithoutAnyUnreleasedSourceThereIsNothingToRefresh, TestUnreleased_AsksOnlyTheSourcesThatAreOn, TestUnreleased_StoreSourceWithoutAPoolWarnsOnceThroughTheGivenLogger, TestVocabulary_IsAbsentWithoutRedis, TestVocabulary_IsKeptInRedisWhenThereIsOne |
| ask | find.Query | find.Answer | TestCharts_AreDeezerAloneEvenWithEveryKeyMissing, TestContent_EachSwitchedOnProviderServesItsJobs, TestDeps_MissingHandlesNamesTheTrackerWhenItIsAbsent, TestDeps_RefusesAProviderTimeoutThatCannotOutlastTheLongestRateLimitQueueWait, TestEnrichment_AsksArtworkProvidersInChainOrder, TestEnrichment_WithoutAMusicBrainzUserAgentAsksNoProvider, TestEveryJobAProviderLogsIsWiredToThatProvider, TestFeaturedArtists_AskMusicBrainzFirstWhenItIsOn, TestFeaturedArtists_WithoutMusicBrainzAskOnlyDeezer, TestFind_AFailedSourceIsAProviderError, TestFind_AMissingQueryIsQRequired, TestFind_AQueryOfOnlySpacesIsQRequired, TestFind_AQueryOfTwoHundredAndOneCharactersIsAnInvalidParam, TestFind_ARefusedSourceIsAProviderRateLimit, TestFind_ASearchOverTheUsersLimitIsRateLimited, TestFind_ATimedOutSourceIsAProviderTimeoutNotAnEmptyAnswer, TestFind_AnswersTheTopResultAndASectionPerKindForATypedQuery, TestFind_NothingFoundIsAnEmptyAnswerNotAnError, TestLiveCatalog_ALengthWhereTheArtistShouldBeIsTheLengthNotAnArtist, TestLiveCatalog_ARefusedRequestIsASourceRefusedError, TestLiveCatalog_ARequestPastItsDeadlineIsASourceTimedOutError, TestLiveCatalog_AServerErrorIsASourceFailedError, TestLiveCatalog_AnAnswerOfAnotherShapeIsASourceFailedErrorNotAnEmptyAnswer, TestLiveCatalog_KeepsTheLiveCatalogContract, TestLiveCatalog_MapsTheSongsVideosAlbumsAndArtistsOfAYouTubeMusicAnswer, TestMemoryLiveCatalog_KeepsTheLiveCatalogContract, TestNew_AfterARollbackItServesTheEarlierVersion, TestNew_LogsOneLinePerProviderForAProdLikeConfig, TestNew_LogsTheSearchOptionsForAProdLikeConfig, TestNew_LogsWhichKeyEachKeyedProviderIsMissing, TestNew_NamesOnlyTheHandleThatIsMissing, TestNew_RankingReplayWiringServesOnlyTheEmbeddedModels, TestNew_RefusesAMissingCatalog, TestNew_RefusesDepsWithoutTheHandlesItNeeds, TestNew_RefusesRateLimitsThatAreNotComplete, TestNew_ServesTheModelsTheRegistryPointsAt, TestNew_WithEveryKeySetDiscogsServesArtwork, TestProviderCalls_UseTheProviderTimeoutAndChartsTheChartTimeout, TestRankingOnlySearch_AsksTheSameSearchersAsTheServingSearch, TestRankingOnlySearch_RanksWithoutDeadlineArtworkResultCachesOrRecording, TestRankingOnlySearch_WithoutRedisKeepsOnlyTheHistory, TestRecordings_AreMusicBrainzAndAbsentWithoutIt, TestSearchSettings_EachSwitchAddsItsOptionOnlyWhenOn, TestSearchSettings_ProviderResultsAreCachedForTheConfiguredTTL, TestSearch_ActivityHearsOfEachStoredSearch, TestSearch_AsksTheProvidersInTableOrder, TestSearch_NeverAsksMusicBrainzEvenWithItsUserAgentSet, TestSearch_SoundCloudFallsBackToYtDlpWhenItsAPIFails, TestSearch_WithRedisARepeatedSearchDoesNotAskAProviderThatAnswered, TestSearch_WithRedisFillsMissingArtworkThroughTheChain, TestSearch_WithoutADatabaseOrRedisStillAnswers, TestUnreleasedRefresh_OnlyAStoreBackedServiceNeedsRefreshing, TestUnreleasedRefresh_WithoutAnyUnreleasedSourceThereIsNothingToRefresh, TestUnreleased_AsksOnlyTheSourcesThatAreOn, TestUnreleased_StoreSourceWithoutAPoolWarnsOnceThroughTheGivenLogger, TestVocabulary_IsAbsentWithoutRedis, TestVocabulary_IsKeptInRedisWhenThereIsOne |
| join | find.Answer | find.Copies | TestCharts_AreDeezerAloneEvenWithEveryKeyMissing, TestContent_EachSwitchedOnProviderServesItsJobs, TestDeps_MissingHandlesNamesTheTrackerWhenItIsAbsent, TestDeps_RefusesAProviderTimeoutThatCannotOutlastTheLongestRateLimitQueueWait, TestEnrichment_AsksArtworkProvidersInChainOrder, TestEnrichment_WithoutAMusicBrainzUserAgentAsksNoProvider, TestEveryJobAProviderLogsIsWiredToThatProvider, TestFeaturedArtists_AskMusicBrainzFirstWhenItIsOn, TestFeaturedArtists_WithoutMusicBrainzAskOnlyDeezer, TestFind_AFailedSourceIsAProviderError, TestFind_AMissingQueryIsQRequired, TestFind_AQueryOfOnlySpacesIsQRequired, TestFind_AQueryOfTwoHundredAndOneCharactersIsAnInvalidParam, TestFind_ARefusedSourceIsAProviderRateLimit, TestFind_ASearchOverTheUsersLimitIsRateLimited, TestFind_ATimedOutSourceIsAProviderTimeoutNotAnEmptyAnswer, TestFind_AnswersTheTopResultAndASectionPerKindForATypedQuery, TestFind_NothingFoundIsAnEmptyAnswerNotAnError, TestJoin_AFeatureCreditInTheTitleDoesNotKeepCopiesApart, TestJoin_AJoinedResultKeepsTheFirstCopysTitleAndFillsWhatItLacks, TestJoin_ASongAndItsVideoWithLengthsWithinFiveSecondsAreOneResult, TestJoin_AccentsAndCaseDoNotKeepCopiesApart, TestJoin_AnAlbumAndASingleOfOneTitleStayApart, TestJoin_TheSameSourceListedTwiceIsOneResult, TestJoin_TheSameTitleAndArtistWithLengthsAMinuteApartStayTwoResults, TestJoin_TheSameTitleByAnotherArtistStaysApart, TestJoin_TwoAlbumsOfOneTitleAndArtistAreOneResult, TestJoin_TwoArtistsOfOneNameFromOneSourceStayApart, TestNew_AfterARollbackItServesTheEarlierVersion, TestNew_LogsOneLinePerProviderForAProdLikeConfig, TestNew_LogsTheSearchOptionsForAProdLikeConfig, TestNew_LogsWhichKeyEachKeyedProviderIsMissing, TestNew_NamesOnlyTheHandleThatIsMissing, TestNew_RankingReplayWiringServesOnlyTheEmbeddedModels, TestNew_RefusesAMissingCatalog, TestNew_RefusesDepsWithoutTheHandlesItNeeds, TestNew_RefusesRateLimitsThatAreNotComplete, TestNew_ServesTheModelsTheRegistryPointsAt, TestNew_WithEveryKeySetDiscogsServesArtwork, TestProviderCalls_UseTheProviderTimeoutAndChartsTheChartTimeout, TestRank_AResultWhoseTitleAndArtistAreTheWholeQueryComesBeforeOneThatOnlyHoldsItsWords, TestRank_AResultWithoutEveryTypedWordIsDroppedWhenOthersHaveThemAll, TestRank_ResultsOfEqualMatchAndPlaceGoArtistThenTrackThenAlbum, TestRank_TheFirstAlbumComesBeforeTheSecondTrack, TestRank_WhenNoResultHoldsEveryTypedWordAllAreKeptInYouTubesOrder, TestRank_WithinOneMatchYouTubesOrderOfEachKindDecides, TestRankingOnlySearch_AsksTheSameSearchersAsTheServingSearch, TestRankingOnlySearch_RanksWithoutDeadlineArtworkResultCachesOrRecording, TestRankingOnlySearch_WithoutRedisKeepsOnlyTheHistory, TestRecordings_AreMusicBrainzAndAbsentWithoutIt, TestSearchSettings_EachSwitchAddsItsOptionOnlyWhenOn, TestSearchSettings_ProviderResultsAreCachedForTheConfiguredTTL, TestSearch_ActivityHearsOfEachStoredSearch, TestSearch_AsksTheProvidersInTableOrder, TestSearch_NeverAsksMusicBrainzEvenWithItsUserAgentSet, TestSearch_SoundCloudFallsBackToYtDlpWhenItsAPIFails, TestSearch_WithRedisARepeatedSearchDoesNotAskAProviderThatAnswered, TestSearch_WithRedisFillsMissingArtworkThroughTheChain, TestSearch_WithoutADatabaseOrRedisStillAnswers, TestUnreleasedRefresh_OnlyAStoreBackedServiceNeedsRefreshing, TestUnreleasedRefresh_WithoutAnyUnreleasedSourceThereIsNothingToRefresh, TestUnreleased_AsksOnlyTheSourcesThatAreOn, TestUnreleased_StoreSourceWithoutAPoolWarnsOnceThroughTheGivenLogger, TestVocabulary_IsAbsentWithoutRedis, TestVocabulary_IsKeptInRedisWhenThereIsOne |
| rank | find.Copies | find.Ranked | TestCharts_AreDeezerAloneEvenWithEveryKeyMissing, TestContent_EachSwitchedOnProviderServesItsJobs, TestDeps_MissingHandlesNamesTheTrackerWhenItIsAbsent, TestDeps_RefusesAProviderTimeoutThatCannotOutlastTheLongestRateLimitQueueWait, TestEnrichment_AsksArtworkProvidersInChainOrder, TestEnrichment_WithoutAMusicBrainzUserAgentAsksNoProvider, TestEveryJobAProviderLogsIsWiredToThatProvider, TestFeaturedArtists_AskMusicBrainzFirstWhenItIsOn, TestFeaturedArtists_WithoutMusicBrainzAskOnlyDeezer, TestFind_AFailedSourceIsAProviderError, TestFind_AMissingQueryIsQRequired, TestFind_AQueryOfOnlySpacesIsQRequired, TestFind_AQueryOfTwoHundredAndOneCharactersIsAnInvalidParam, TestFind_ARefusedSourceIsAProviderRateLimit, TestFind_ASearchOverTheUsersLimitIsRateLimited, TestFind_ATimedOutSourceIsAProviderTimeoutNotAnEmptyAnswer, TestFind_AnswersTheTopResultAndASectionPerKindForATypedQuery, TestFind_NothingFoundIsAnEmptyAnswerNotAnError, TestNew_AfterARollbackItServesTheEarlierVersion, TestNew_LogsOneLinePerProviderForAProdLikeConfig, TestNew_LogsTheSearchOptionsForAProdLikeConfig, TestNew_LogsWhichKeyEachKeyedProviderIsMissing, TestNew_NamesOnlyTheHandleThatIsMissing, TestNew_RankingReplayWiringServesOnlyTheEmbeddedModels, TestNew_RefusesAMissingCatalog, TestNew_RefusesDepsWithoutTheHandlesItNeeds, TestNew_RefusesRateLimitsThatAreNotComplete, TestNew_ServesTheModelsTheRegistryPointsAt, TestNew_WithEveryKeySetDiscogsServesArtwork, TestProviderCalls_UseTheProviderTimeoutAndChartsTheChartTimeout, TestRank_AResultWhoseTitleAndArtistAreTheWholeQueryComesBeforeOneThatOnlyHoldsItsWords, TestRank_AResultWithoutEveryTypedWordIsDroppedWhenOthersHaveThemAll, TestRank_ResultsOfEqualMatchAndPlaceGoArtistThenTrackThenAlbum, TestRank_TheFirstAlbumComesBeforeTheSecondTrack, TestRank_WhenNoResultHoldsEveryTypedWordAllAreKeptInYouTubesOrder, TestRank_WithinOneMatchYouTubesOrderOfEachKindDecides, TestRankingOnlySearch_AsksTheSameSearchersAsTheServingSearch, TestRankingOnlySearch_RanksWithoutDeadlineArtworkResultCachesOrRecording, TestRankingOnlySearch_WithoutRedisKeepsOnlyTheHistory, TestRecordings_AreMusicBrainzAndAbsentWithoutIt, TestSearchSettings_EachSwitchAddsItsOptionOnlyWhenOn, TestSearchSettings_ProviderResultsAreCachedForTheConfiguredTTL, TestSearch_ActivityHearsOfEachStoredSearch, TestSearch_AsksTheProvidersInTableOrder, TestSearch_NeverAsksMusicBrainzEvenWithItsUserAgentSet, TestSearch_SoundCloudFallsBackToYtDlpWhenItsAPIFails, TestSearch_WithRedisARepeatedSearchDoesNotAskAProviderThatAnswered, TestSearch_WithRedisFillsMissingArtworkThroughTheChain, TestSearch_WithoutADatabaseOrRedisStillAnswers, TestUnreleasedRefresh_OnlyAStoreBackedServiceNeedsRefreshing, TestUnreleasedRefresh_WithoutAnyUnreleasedSourceThereIsNothingToRefresh, TestUnreleased_AsksOnlyTheSourcesThatAreOn, TestUnreleased_StoreSourceWithoutAPoolWarnsOnceThroughTheGivenLogger, TestVocabulary_IsAbsentWithoutRedis, TestVocabulary_IsKeptInRedisWhenThereIsOne |
| slate | find.Ranked | find.Slate | TestCharts_AreDeezerAloneEvenWithEveryKeyMissing, TestContent_EachSwitchedOnProviderServesItsJobs, TestDeps_MissingHandlesNamesTheTrackerWhenItIsAbsent, TestDeps_RefusesAProviderTimeoutThatCannotOutlastTheLongestRateLimitQueueWait, TestEnrichment_AsksArtworkProvidersInChainOrder, TestEnrichment_WithoutAMusicBrainzUserAgentAsksNoProvider, TestEveryJobAProviderLogsIsWiredToThatProvider, TestFeaturedArtists_AskMusicBrainzFirstWhenItIsOn, TestFeaturedArtists_WithoutMusicBrainzAskOnlyDeezer, TestFind_AFailedSourceIsAProviderError, TestFind_AMissingQueryIsQRequired, TestFind_AQueryOfOnlySpacesIsQRequired, TestFind_AQueryOfTwoHundredAndOneCharactersIsAnInvalidParam, TestFind_ARefusedSourceIsAProviderRateLimit, TestFind_ASearchOverTheUsersLimitIsRateLimited, TestFind_ATimedOutSourceIsAProviderTimeoutNotAnEmptyAnswer, TestFind_AnswersTheTopResultAndASectionPerKindForATypedQuery, TestFind_NothingFoundIsAnEmptyAnswerNotAnError, TestNewSlate_ASectionShowsTenAndSaysThereIsMore, TestNewSlate_NothingFoundHasNoTopAndNoSection, TestNewSlate_TheFirstResultIsOnTopAndTheRestFormOneSectionPerKindInTheOrderTheyFirstAppear, TestNew_AfterARollbackItServesTheEarlierVersion, TestNew_LogsOneLinePerProviderForAProdLikeConfig, TestNew_LogsTheSearchOptionsForAProdLikeConfig, TestNew_LogsWhichKeyEachKeyedProviderIsMissing, TestNew_NamesOnlyTheHandleThatIsMissing, TestNew_RankingReplayWiringServesOnlyTheEmbeddedModels, TestNew_RefusesAMissingCatalog, TestNew_RefusesDepsWithoutTheHandlesItNeeds, TestNew_RefusesRateLimitsThatAreNotComplete, TestNew_ServesTheModelsTheRegistryPointsAt, TestNew_WithEveryKeySetDiscogsServesArtwork, TestProviderCalls_UseTheProviderTimeoutAndChartsTheChartTimeout, TestRankingOnlySearch_AsksTheSameSearchersAsTheServingSearch, TestRankingOnlySearch_RanksWithoutDeadlineArtworkResultCachesOrRecording, TestRankingOnlySearch_WithoutRedisKeepsOnlyTheHistory, TestRecordings_AreMusicBrainzAndAbsentWithoutIt, TestSearchSettings_EachSwitchAddsItsOptionOnlyWhenOn, TestSearchSettings_ProviderResultsAreCachedForTheConfiguredTTL, TestSearch_ActivityHearsOfEachStoredSearch, TestSearch_AsksTheProvidersInTableOrder, TestSearch_NeverAsksMusicBrainzEvenWithItsUserAgentSet, TestSearch_SoundCloudFallsBackToYtDlpWhenItsAPIFails, TestSearch_WithRedisARepeatedSearchDoesNotAskAProviderThatAnswered, TestSearch_WithRedisFillsMissingArtworkThroughTheChain, TestSearch_WithoutADatabaseOrRedisStillAnswers, TestUnreleasedRefresh_OnlyAStoreBackedServiceNeedsRefreshing, TestUnreleasedRefresh_WithoutAnyUnreleasedSourceThereIsNothingToRefresh, TestUnreleased_AsksOnlyTheSourcesThatAreOn, TestUnreleased_StoreSourceWithoutAPoolWarnsOnceThroughTheGivenLogger, TestVocabulary_IsAbsentWithoutRedis, TestVocabulary_IsKeptInRedisWhenThereIsOne |
