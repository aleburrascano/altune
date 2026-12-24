# search diagrams

Drawn from the code by `go run ./scripts/diagrams .` in `apps/api`. `apps/api/checks/diagrams.sh` fails when this file is stale.

## Outside

```mermaid
flowchart LR
  m_app["app"] -->|16| m_search["search"]
  m_search -->|31| m_platform_outbound["platform/outbound"]
  m_search -->|365| shared["shared"]
  m_search --> h_api_partner_spotify_com(["api-partner.spotify.com"])
  m_search --> h_api_v2_soundcloud_com(["api-v2.soundcloud.com"])
  m_search --> h_api_deezer_com(["api.deezer.com"])
  m_search --> h_api_discogs_com(["api.discogs.com"])
  m_search --> h_api_genius_com(["api.genius.com"])
  m_search --> h_api_listenbrainz_org(["api.listenbrainz.org"])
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
  m_search --> h_www_youtube_com(["www.youtube.com"])
```

| Shared package | Import lines |
|---|---|
| apierror | 13 |
| apispec | 11 |
| background | 26 |
| clock | 61 |
| correlation | 3 |
| database | 7 |
| eventfields | 1 |
| expiringcache | 2 |
| httpserver | 14 |
| ids | 41 |
| logging | 47 |
| music | 81 |
| parallel | 9 |
| pipeline | 3 |
| random | 7 |
| redact | 16 |
| requestuser | 7 |
| resilience | 9 |
| telemetry | 7 |

## Inside

```mermaid
flowchart LR
  door["door"] -->|1| wiring["wiring"]
  door -->|1| shell["shell"]
  door -->|1| ports["ports"]
  door -->|1| core["core"]
  door -->|4| adapters["adapters (24)"]
  door -->|1| learning["learning"]
  wiring -->|8| shell
  wiring -->|5| ports
  wiring -->|7| core
  wiring -->|29| adapters
  wiring -->|4| learning
  shell -->|46| ports
  shell -->|71| core
  ports -->|5| core
  adapters -->|15| shell
  adapters -->|50| ports
  adapters -->|146| core
  contracttest["contracttest"] -->|13| ports
  contracttest -->|21| core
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
| ports.AlbumCatalog | memory.AlbumCatalog, ytmusic.LiveCatalog |
| ports.AlbumContentProvider | applemusic.AppleMusicAdapter, deezer.DeezerAdapter, itunes.ITunesAdapter, memory.AlbumContentProvider, memory.CountingAlbumTracksProvider, soundcloud.SoundCloudAPIAdapter, spotify.SpotifyAdapter |
| ports.ArtistCatalog | memory.ArtistCatalog, ytmusic.LiveCatalog |
| ports.ArtistCatalogTitles | memory.ArtistCatalogTitles |
| ports.ArtistContentProvider | applemusic.AppleMusicAdapter, deezer.DeezerAdapter, itunes.ITunesAdapter, memory.ArtistContentProvider, soundcloud.SoundCloudAPIAdapter, spotify.SpotifyAdapter |
| ports.ArtistIdentityResolver | musicbrainz.MusicBrainzAdapter |
| ports.ArtworkCache | cache.RedisArtworkCache, memory.FakeArtworkCache |
| ports.ArtworkLookup | coverartarchive.CoverArtArchiveIdentityResolver, coverartarchive.CoverArtArchiveResolver, deezer.DeezerAdapter, discogs.DiscogsAdapter, fanarttv.FanartTvArtworkLookup, genius.GeniusArtworkLookup, itunes.ITunesAdapter, memory.ArtworkLookup, soundcloud.SoundCloudAPIAdapter, spotify.SpotifyArtworkLookup, theaudiodb.Adapter, ytmusic.YouTubeMusicArtworkLookup |
| ports.Catalog | memory.Catalog, musicbrainz.StoreCatalog |
| ports.ChartProvider | deezer.DeezerAdapter |
| ports.Covers | coverartarchive.StoreCovers, memory.Covers |
| ports.Credits | itunes.StoreCredits, memory.Credits |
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
| ports.FillLane | memory.FakeLane, memory.Lane |
| ports.GeniusSongCatalog | genius.SongCatalog, memory.GeniusSongCatalog |
| ports.HeldResultsCache | cache.RedisResultCache, memory.FakeResultCache |
| ports.HistoryEraser | memory.FakeHistoryEraser, memory.HistoryRepo, persistence.PostgresSearchHistoryRepository |
| ports.HistoryReader | memory.FakeHistoryReader, memory.HistoryRepo, persistence.PostgresSearchHistoryRepository |
| ports.HistoryWriter | memory.FakeHistoryWriter, memory.HistoryRepo, persistence.PostgresSearchHistoryRepository |
| ports.IdentityArtworkLookup | coverartarchive.CoverArtArchiveIdentityResolver, discogs.DiscogsAdapter, spotify.SpotifyArtworkLookup |
| ports.Listens | listenbrainz.Listens, memory.Listens |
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
| ports.StoreFacts | memory.StoreFacts, persistence.PostgresStoreFacts |
| ports.StoreQueue | memory.StoreQueue, persistence.PostgresStoreQueue |
| ports.TaggingArtworkLookup | artworkfallback.ChainedArtworkLookup, memory.ArtworkLookup |
| ports.TapReader | persistence.PostgresEventStore |
| ports.TrackNumberFiller | none |
| ports.TrackerIndexCache | cache.RedisTrackerIndexCache, fansheets.NoIndexCache |
| ports.TrackerSongs | fansheets.Client, memory.TrackerSongs |
| ports.TrainingStore | memory.TrainingStore, persistence.PostgresTrainingStore |
| ports.UnreleasedCache | cache.RedisUnreleasedCache |
| ports.UnreleasedStore | memory.UnreleasedStore, persistence.PostgresUnreleasedStore |

## Pipeline album.New

```mermaid
flowchart LR
  p0(( )) -->|"album.Request"| p1["ask"]
  p1 -->|"album.Known"| p2["recall"]
  p2 -->|"album.Known"| p3["own"]
  p3 -->|"album.Known"| p4["view"]
  p4 -->|"album.View"| p5["remember"]
  p5 -->|"album.View"| p6(( ))
```

| Step | Takes | Gives | Tests |
|---|---|---|---|
| ask | album.Request | album.Known | none |
| recall | album.Known | album.Known | TestAlbum_AFailingLibraryStillAnswersTheTracksWithoutOwnership, TestAlbum_AFailingStoreStillAnswersWhatYouTubeFound, TestAlbum_AStoredAlbumAnswersItsTypeLabelGenresRatingAndCopyright, TestAlbum_ATrackTheListenerOwnsAnswersItsLibraryIDAndStatus, TestAlbum_AValueNotKnownIsLeftOutAndTheListsAreNeverNull, TestAlbum_AnAlbumYouTubeDoesNotKnowIsContentUnserved, TestAlbum_AnIDThatIsNotMPREbAndElevenCharactersIsAnInvalidParameter, TestAlbum_AnotherListenersLibraryOwnsNothingHere, TestAlbum_AnswersTheAlbumAndItsTracksFromYouTube, TestAlbum_ThePageQueuesTheAlbumAndNoTrack, TestAlbum_YouTubeRefusingTimingOutOrFailingGivesTheErrorsSearchGives, TestContent_EachSwitchedOnProviderServesItsJobs, TestEnrichment_AsksArtworkProvidersInChainOrder, TestEnrichment_WithoutAMusicBrainzUserAgentAsksNoProvider, TestProviderCalls_UseTheProviderTimeoutAndChartsTheChartTimeout, TestSearchSettings_ProviderResultsAreCachedForTheConfiguredTTL, TestSearch_ActivityHearsOfEachStoredSearch, TestSearch_WithRedisARepeatedSearchDoesNotAskAProviderThatAnswered, TestSearch_WithRedisFillsMissingArtworkThroughTheChain, TestSearch_WithoutADatabaseOrRedisStillAnswers, TestUnreleased_AsksOnlyTheSourcesThatAreOn, TestView_AnUnknownAlbumIsTheUnknownAlbumErrorAndNothingIsRemembered, TestView_TheStoreAndTheLibraryFillThePageBeforeTheViewIsRemembered |
| own | album.Known | album.Known | TestAlbum_AFailingLibraryStillAnswersTheTracksWithoutOwnership, TestAlbum_AFailingStoreStillAnswersWhatYouTubeFound, TestAlbum_AStoredAlbumAnswersItsTypeLabelGenresRatingAndCopyright, TestAlbum_ATrackTheListenerOwnsAnswersItsLibraryIDAndStatus, TestAlbum_AValueNotKnownIsLeftOutAndTheListsAreNeverNull, TestAlbum_AnAlbumYouTubeDoesNotKnowIsContentUnserved, TestAlbum_AnIDThatIsNotMPREbAndElevenCharactersIsAnInvalidParameter, TestAlbum_AnotherListenersLibraryOwnsNothingHere, TestAlbum_AnswersTheAlbumAndItsTracksFromYouTube, TestAlbum_ThePageQueuesTheAlbumAndNoTrack, TestAlbum_YouTubeRefusingTimingOutOrFailingGivesTheErrorsSearchGives, TestContent_EachSwitchedOnProviderServesItsJobs, TestEnrichment_AsksArtworkProvidersInChainOrder, TestEnrichment_WithoutAMusicBrainzUserAgentAsksNoProvider, TestProviderCalls_UseTheProviderTimeoutAndChartsTheChartTimeout, TestSearchSettings_ProviderResultsAreCachedForTheConfiguredTTL, TestSearch_ActivityHearsOfEachStoredSearch, TestSearch_WithRedisARepeatedSearchDoesNotAskAProviderThatAnswered, TestSearch_WithRedisFillsMissingArtworkThroughTheChain, TestSearch_WithoutADatabaseOrRedisStillAnswers, TestUnreleased_AsksOnlyTheSourcesThatAreOn, TestView_AnUnknownAlbumIsTheUnknownAlbumErrorAndNothingIsRemembered, TestView_TheStoreAndTheLibraryFillThePageBeforeTheViewIsRemembered |
| view | album.Known | album.View | TestAlbum_AFailingLibraryStillAnswersTheTracksWithoutOwnership, TestAlbum_AFailingStoreStillAnswersWhatYouTubeFound, TestAlbum_AStoredAlbumAnswersItsTypeLabelGenresRatingAndCopyright, TestAlbum_ATrackTheListenerOwnsAnswersItsLibraryIDAndStatus, TestAlbum_AValueNotKnownIsLeftOutAndTheListsAreNeverNull, TestAlbum_AnAlbumYouTubeDoesNotKnowIsContentUnserved, TestAlbum_AnIDThatIsNotMPREbAndElevenCharactersIsAnInvalidParameter, TestAlbum_AnotherListenersLibraryOwnsNothingHere, TestAlbum_AnswersTheAlbumAndItsTracksFromYouTube, TestAlbum_ThePageQueuesTheAlbumAndNoTrack, TestAlbum_YouTubeRefusingTimingOutOrFailingGivesTheErrorsSearchGives, TestContent_EachSwitchedOnProviderServesItsJobs, TestEnrichment_AsksArtworkProvidersInChainOrder, TestEnrichment_WithoutAMusicBrainzUserAgentAsksNoProvider, TestMemory_RememberAlbumQueuesTheAlbumAndNoTrackOffTheRequestWithinItsWriteTimeout, TestProviderCalls_UseTheProviderTimeoutAndChartsTheChartTimeout, TestSearchSettings_ProviderResultsAreCachedForTheConfiguredTTL, TestSearch_ActivityHearsOfEachStoredSearch, TestSearch_WithRedisARepeatedSearchDoesNotAskAProviderThatAnswered, TestSearch_WithRedisFillsMissingArtworkThroughTheChain, TestSearch_WithoutADatabaseOrRedisStillAnswers, TestUnreleased_AsksOnlyTheSourcesThatAreOn, TestViewOf_ALiveReleaseGroupIsLiveWhateverEitherTypeSays, TestViewOf_AStaleStoredLinkShowsYouTubeOnly, TestViewOf_AStoredAlbumShowsItsLabelGenresRatingAndCopyright, TestViewOf_AStoredCompilationIsACompilation, TestViewOf_ATrackTheListenerOwnsCarriesItsLibraryTrackAndStatus, TestViewOf_AYearOrCoverYouTubeLacksComesFromTheStoreAndYouTubesWinOtherwise, TestViewOf_AnAlbumTheStoreFoundNothingForShowsYouTubeOnly, TestViewOf_TheAlbumShowsYouTubesTitleArtistsYearTypeExplicitFlagCoverAndLink, TestViewOf_TheStoresMusicBrainzTypeWinsOverYouTubes, TestViewOf_TheTracksComeInYouTubesOrderWithTheirNumbersLengthsArtistsAndLinks, TestViewOf_YouTubesTypeStandsWhenTheStoreKnowsNone, TestView_AnUnknownAlbumIsTheUnknownAlbumErrorAndNothingIsRemembered, TestView_TheStoreAndTheLibraryFillThePageBeforeTheViewIsRemembered, TestWantedOf_AStoredAlbumIsQueuedAgainOnlyOnceItsLinkIsStale, TestWantedOf_QueuesTheAlbumOnlyNeverItsTracks |
| remember | album.View | album.View | TestAlbum_AFailingLibraryStillAnswersTheTracksWithoutOwnership, TestAlbum_AFailingStoreStillAnswersWhatYouTubeFound, TestAlbum_AStoredAlbumAnswersItsTypeLabelGenresRatingAndCopyright, TestAlbum_ATrackTheListenerOwnsAnswersItsLibraryIDAndStatus, TestAlbum_AValueNotKnownIsLeftOutAndTheListsAreNeverNull, TestAlbum_AnAlbumYouTubeDoesNotKnowIsContentUnserved, TestAlbum_AnIDThatIsNotMPREbAndElevenCharactersIsAnInvalidParameter, TestAlbum_AnotherListenersLibraryOwnsNothingHere, TestAlbum_AnswersTheAlbumAndItsTracksFromYouTube, TestAlbum_ThePageQueuesTheAlbumAndNoTrack, TestAlbum_YouTubeRefusingTimingOutOrFailingGivesTheErrorsSearchGives, TestContent_EachSwitchedOnProviderServesItsJobs, TestEnrichment_AsksArtworkProvidersInChainOrder, TestEnrichment_WithoutAMusicBrainzUserAgentAsksNoProvider, TestProviderCalls_UseTheProviderTimeoutAndChartsTheChartTimeout, TestSearchSettings_ProviderResultsAreCachedForTheConfiguredTTL, TestSearch_ActivityHearsOfEachStoredSearch, TestSearch_WithRedisARepeatedSearchDoesNotAskAProviderThatAnswered, TestSearch_WithRedisFillsMissingArtworkThroughTheChain, TestSearch_WithoutADatabaseOrRedisStillAnswers, TestUnreleased_AsksOnlyTheSourcesThatAreOn, TestView_AnUnknownAlbumIsTheUnknownAlbumErrorAndNothingIsRemembered, TestView_TheStoreAndTheLibraryFillThePageBeforeTheViewIsRemembered |

## Pipeline artist.New

```mermaid
flowchart LR
  p0(( )) -->|"artist.Channel"| p1["ask"]
  p1 -->|"artist.Page"| p2["recall"]
  p2 -->|"artist.Known"| p3["sections"]
  p3 -->|"artist.View"| p4["remember"]
  p4 -->|"artist.View"| p5(( ))
```

| Step | Takes | Gives | Tests |
|---|---|---|---|
| ask | artist.Channel | artist.Page | TestArtistCatalog_KeepsTheArtistCatalogContract, TestArtistPage_APageWhoseHeaderItCannotReadIsASourceFailedErrorNotAnUnknownArtist, TestArtist_AChannelThatIsNotUCAndTwentyTwoCharactersIsAnInvalidParameter, TestArtist_AChannelYouTubeDoesNotKnowIsContentUnserved, TestArtist_AFailingStoreStillAnswersWhatYouTubeFound, TestArtist_AFullListThatCouldNotBeReadShowsWhatThePageHadAndIsPartial, TestArtist_AStoredArtistAnswersItsAreaGenresAndRating, TestArtist_AlbumsTheStoreLinksToLiveAndCompilationGroupsGetTheirOwnSections, TestArtist_AnswersTheArtistAndItsSectionsInOrderFromYouTube, TestArtist_ThePageQueuesTheArtistAndEveryRelease, TestArtist_YouTubeRefusingTimingOutOrFailingGivesTheErrorsSearchGives, TestContent_EachSwitchedOnProviderServesItsJobs, TestEnrichment_AsksArtworkProvidersInChainOrder, TestEnrichment_WithoutAMusicBrainzUserAgentAsksNoProvider, TestLiveCatalog_AFullListThatFailsKeepsTheFirstTenOfThePageAndIsPartial, TestLiveCatalog_ASongLengthCallThatFailsLeavesTheSongsWithoutLengthsAndSaysSo, TestLiveCatalog_AnArtistPageGivesTheNameLargestPhotoWholeAboutTextAudienceAndViews, TestLiveCatalog_AnArtistPageLeavesOutVideosLivePerformancesAndPlaylists, TestLiveCatalog_AnArtistPageMakesFourYouTubeCalls, TestLiveCatalog_AnArtistPagePastItsDeadlineIsTheSourceTimedOutError, TestLiveCatalog_AnArtistPageThatShowsSubscribersHasNoAudience, TestLiveCatalog_AnArtistPageYouTubeRefusesIsTheSourceRefusedErrorSearchGives, TestLiveCatalog_FansAlsoLikeAreTheArtistsWithTheirChannels, TestLiveCatalog_KeepsTheArtistCatalogContract, TestLiveCatalog_TheFullAlbumsAndSinglesListsReplaceTheFirstTen, TestLiveCatalog_TopSongsHoldTheirArtistsAlbumExplicitFlagAndTheLengthsOfTheQueue, TestProviderCalls_UseTheProviderTimeoutAndChartsTheChartTimeout, TestSearchSettings_ProviderResultsAreCachedForTheConfiguredTTL, TestSearch_ActivityHearsOfEachStoredSearch, TestSearch_WithRedisARepeatedSearchDoesNotAskAProviderThatAnswered, TestSearch_WithRedisFillsMissingArtworkThroughTheChain, TestSearch_WithoutADatabaseOrRedisStillAnswers, TestUnreleased_AsksOnlyTheSourcesThatAreOn, TestView_AnUnknownArtistIsTheUnknownArtistErrorAndNothingIsRemembered, TestView_TheStoreSortsThePagesReleasesBeforeTheViewIsRemembered |
| recall | artist.Page | artist.Known | TestArtist_AChannelThatIsNotUCAndTwentyTwoCharactersIsAnInvalidParameter, TestArtist_AChannelYouTubeDoesNotKnowIsContentUnserved, TestArtist_AFailingStoreStillAnswersWhatYouTubeFound, TestArtist_AFullListThatCouldNotBeReadShowsWhatThePageHadAndIsPartial, TestArtist_AStoredArtistAnswersItsAreaGenresAndRating, TestArtist_AlbumsTheStoreLinksToLiveAndCompilationGroupsGetTheirOwnSections, TestArtist_AnswersTheArtistAndItsSectionsInOrderFromYouTube, TestArtist_ThePageQueuesTheArtistAndEveryRelease, TestArtist_YouTubeRefusingTimingOutOrFailingGivesTheErrorsSearchGives, TestContent_EachSwitchedOnProviderServesItsJobs, TestEnrichment_AsksArtworkProvidersInChainOrder, TestEnrichment_WithoutAMusicBrainzUserAgentAsksNoProvider, TestProviderCalls_UseTheProviderTimeoutAndChartsTheChartTimeout, TestSearchSettings_ProviderResultsAreCachedForTheConfiguredTTL, TestSearch_ActivityHearsOfEachStoredSearch, TestSearch_WithRedisARepeatedSearchDoesNotAskAProviderThatAnswered, TestSearch_WithRedisFillsMissingArtworkThroughTheChain, TestSearch_WithoutADatabaseOrRedisStillAnswers, TestUnreleased_AsksOnlyTheSourcesThatAreOn, TestView_AnUnknownArtistIsTheUnknownArtistErrorAndNothingIsRemembered, TestView_TheStoreSortsThePagesReleasesBeforeTheViewIsRemembered |
| sections | artist.Known | artist.View | TestArtist_AChannelThatIsNotUCAndTwentyTwoCharactersIsAnInvalidParameter, TestArtist_AChannelYouTubeDoesNotKnowIsContentUnserved, TestArtist_AFailingStoreStillAnswersWhatYouTubeFound, TestArtist_AFullListThatCouldNotBeReadShowsWhatThePageHadAndIsPartial, TestArtist_AStoredArtistAnswersItsAreaGenresAndRating, TestArtist_AlbumsTheStoreLinksToLiveAndCompilationGroupsGetTheirOwnSections, TestArtist_AnswersTheArtistAndItsSectionsInOrderFromYouTube, TestArtist_ThePageQueuesTheArtistAndEveryRelease, TestArtist_YouTubeRefusingTimingOutOrFailingGivesTheErrorsSearchGives, TestContent_EachSwitchedOnProviderServesItsJobs, TestEnrichment_AsksArtworkProvidersInChainOrder, TestEnrichment_WithoutAMusicBrainzUserAgentAsksNoProvider, TestMemory_RememberArtistQueuesTheArtistAndItsReleasesOffTheRequestWithinItsWriteTimeout, TestProviderCalls_UseTheProviderTimeoutAndChartsTheChartTimeout, TestSearchSettings_ProviderResultsAreCachedForTheConfiguredTTL, TestSearch_ActivityHearsOfEachStoredSearch, TestSearch_WithRedisARepeatedSearchDoesNotAskAProviderThatAnswered, TestSearch_WithRedisFillsMissingArtworkThroughTheChain, TestSearch_WithoutADatabaseOrRedisStillAnswers, TestUnreleased_AsksOnlyTheSourcesThatAreOn, TestViewOf_ACompletePageIsNotPartial, TestViewOf_ALiveCompilationMovesToLive, TestViewOf_ASinglesListThatCouldNotBeCompletedSaysSoForEPsAndSingles, TestViewOf_AStoredArtistShowsItsAreaGenresAndRating, TestViewOf_AStoredReleaseGetsItsMusicBrainzIDAndYear, TestViewOf_AnAlbumListThatCouldNotBeCompletedSaysSoForAlbumsLiveAndCompilations, TestViewOf_AnAlbumTheStoreLinksToACompilationMovesToCompilations, TestViewOf_AnAlbumTheStoreLinksToALiveReleaseGroupMovesToLive, TestViewOf_AnAlbumWhoseStoredLinkIsStaleStaysUnderAlbums, TestViewOf_AnArtistWhoseStoredLinkIsStaleShowsNoStoreFacts, TestViewOf_AnEmptySectionIsLeftOut, TestViewOf_FansAlsoLikeShowsTenArtists, TestViewOf_SinglesAndEPsAreSplitByTheTypeYouTubeGives, TestViewOf_TheHeaderNamesTheArtistWithItsPhotoAboutAudienceViewsAndChannel, TestViewOf_TheSectionsComeInTheOrderTopSongsAlbumsEPsSinglesFansAlsoLike, TestViewOf_TopSongsShowFive, TestView_AnUnknownArtistIsTheUnknownArtistErrorAndNothingIsRemembered, TestView_TheStoreSortsThePagesReleasesBeforeTheViewIsRemembered, TestWantedOf_AStoredArtistIsNotQueuedAgain, TestWantedOf_QueuesTheArtistAndEveryReleaseWithoutAFreshLink |
| remember | artist.View | artist.View | TestArtist_AChannelThatIsNotUCAndTwentyTwoCharactersIsAnInvalidParameter, TestArtist_AChannelYouTubeDoesNotKnowIsContentUnserved, TestArtist_AFailingStoreStillAnswersWhatYouTubeFound, TestArtist_AFullListThatCouldNotBeReadShowsWhatThePageHadAndIsPartial, TestArtist_AStoredArtistAnswersItsAreaGenresAndRating, TestArtist_AlbumsTheStoreLinksToLiveAndCompilationGroupsGetTheirOwnSections, TestArtist_AnswersTheArtistAndItsSectionsInOrderFromYouTube, TestArtist_ThePageQueuesTheArtistAndEveryRelease, TestArtist_YouTubeRefusingTimingOutOrFailingGivesTheErrorsSearchGives, TestContent_EachSwitchedOnProviderServesItsJobs, TestEnrichment_AsksArtworkProvidersInChainOrder, TestEnrichment_WithoutAMusicBrainzUserAgentAsksNoProvider, TestProviderCalls_UseTheProviderTimeoutAndChartsTheChartTimeout, TestSearchSettings_ProviderResultsAreCachedForTheConfiguredTTL, TestSearch_ActivityHearsOfEachStoredSearch, TestSearch_WithRedisARepeatedSearchDoesNotAskAProviderThatAnswered, TestSearch_WithRedisFillsMissingArtworkThroughTheChain, TestSearch_WithoutADatabaseOrRedisStillAnswers, TestUnreleased_AsksOnlyTheSourcesThatAreOn, TestView_AnUnknownArtistIsTheUnknownArtistErrorAndNothingIsRemembered, TestView_TheStoreSortsThePagesReleasesBeforeTheViewIsRemembered |

## Pipeline find.New

```mermaid
flowchart LR
  p0(( )) -->|"find.Query"| p1["ask"]
  p1 -->|"find.Answer"| p2["join"]
  p2 -->|"find.Copies"| p3["recall"]
  p3 -->|"find.Copies"| p4["rank"]
  p4 -->|"find.Ranked"| p5["slate"]
  p5 -->|"find.Slate"| p6["remember"]
  p6 -->|"find.Slate"| p7(( ))
```

| Step | Takes | Gives | Tests |
|---|---|---|---|
| ask | find.Query | find.Answer | TestContent_EachSwitchedOnProviderServesItsJobs, TestEnrichment_AsksArtworkProvidersInChainOrder, TestEnrichment_WithoutAMusicBrainzUserAgentAsksNoProvider, TestFind_AFailedSourceIsAProviderError, TestFind_AFailingStoreStillAnswersWhatYouTubeFound, TestFind_AMissingQueryIsQRequired, TestFind_AQueryOfOnlySpacesIsQRequired, TestFind_AQueryOfTwoHundredAndOneCharactersIsAnInvalidParam, TestFind_ARefusedSourceIsAProviderRateLimit, TestFind_ASearchOverTheUsersLimitIsRateLimited, TestFind_AStoredAlbumAnswersWithItsMusicBrainzYearAndCover, TestFind_ATimedOutSourceIsAProviderTimeoutNotAnEmptyAnswer, TestFind_AnswersTheTopResultAndASectionPerKindForATypedQuery, TestFind_EachFoundItemCarriesTheKeysTheLibraryAndFavouritesMatch, TestFind_NothingFoundIsAnEmptyAnswerNotAnError, TestFind_TheStoreFillsTheCopiesBeforeRankingAndRemembersTheSlate, TestLiveCatalog_ALengthWhereTheArtistShouldBeIsTheLengthNotAnArtist, TestLiveCatalog_APageThatFoundNothingIsAnEmptyAnswer, TestLiveCatalog_APageWithoutSearchResultsIsASourceFailedErrorNotAnEmptyAnswer, TestLiveCatalog_ARefusedRequestIsASourceRefusedError, TestLiveCatalog_ARequestPastItsDeadlineIsASourceTimedOutError, TestLiveCatalog_AServerErrorIsASourceFailedError, TestLiveCatalog_ASongOrVideoWithoutALengthInTheSearchGetsItFromYouTubesQueue, TestLiveCatalog_AnAnswerOfAnotherShapeIsASourceFailedErrorNotAnEmptyAnswer, TestLiveCatalog_KeepsTheLiveCatalogContract, TestLiveCatalog_MapsTheSongsVideosAlbumsAndArtistsOfAYouTubeMusicAnswer, TestLiveCatalog_WhenTheQueueFailsItSaysSoOnceInTheLogWithoutTheQuery, TestLiveCatalog_WhenTheQueueFailsTheAnswerKeepsItsItemsWithoutTheirLengths, TestMemoryLiveCatalog_KeepsTheLiveCatalogContract, TestProviderCalls_UseTheProviderTimeoutAndChartsTheChartTimeout, TestSearchSettings_ProviderResultsAreCachedForTheConfiguredTTL, TestSearch_ActivityHearsOfEachStoredSearch, TestSearch_WithRedisARepeatedSearchDoesNotAskAProviderThatAnswered, TestSearch_WithRedisFillsMissingArtworkThroughTheChain, TestSearch_WithoutADatabaseOrRedisStillAnswers, TestUnreleased_AsksOnlyTheSourcesThatAreOn |
| join | find.Answer | find.Copies | TestContent_EachSwitchedOnProviderServesItsJobs, TestEnrichment_AsksArtworkProvidersInChainOrder, TestEnrichment_WithoutAMusicBrainzUserAgentAsksNoProvider, TestFind_AFailedSourceIsAProviderError, TestFind_AFailingStoreStillAnswersWhatYouTubeFound, TestFind_AMissingQueryIsQRequired, TestFind_AQueryOfOnlySpacesIsQRequired, TestFind_AQueryOfTwoHundredAndOneCharactersIsAnInvalidParam, TestFind_ARefusedSourceIsAProviderRateLimit, TestFind_ASearchOverTheUsersLimitIsRateLimited, TestFind_AStoredAlbumAnswersWithItsMusicBrainzYearAndCover, TestFind_ATimedOutSourceIsAProviderTimeoutNotAnEmptyAnswer, TestFind_AnswersTheTopResultAndASectionPerKindForATypedQuery, TestFind_EachFoundItemCarriesTheKeysTheLibraryAndFavouritesMatch, TestFind_NothingFoundIsAnEmptyAnswerNotAnError, TestFind_TheStoreFillsTheCopiesBeforeRankingAndRemembersTheSlate, TestJoin_AFeatureCreditInTheTitleDoesNotKeepCopiesApart, TestJoin_AJoinedResultKeepsTheFirstCopysTitleAndFillsWhatItLacks, TestJoin_ASongAndItsVideoWithLengthsWithinFiveSecondsAreOneResult, TestJoin_AccentsAndCaseDoNotKeepCopiesApart, TestJoin_AnAlbumAndASingleOfOneTitleStayApart, TestJoin_TheSameSourceListedTwiceIsOneResult, TestJoin_TheSameTitleAndArtistWithLengthsAMinuteApartStayTwoResults, TestJoin_TheSameTitleByAnotherArtistStaysApart, TestJoin_TwoAlbumsOfOneTitleAndArtistAreOneResult, TestJoin_TwoArtistsOfOneNameFromOneSourceStayApart, TestProviderCalls_UseTheProviderTimeoutAndChartsTheChartTimeout, TestRank_AResultWhoseTitleAndArtistAreTheWholeQueryComesBeforeOneThatOnlyHoldsItsWords, TestRank_AResultWithoutEveryTypedWordIsDroppedWhenOthersHaveThemAll, TestRank_ResultsOfEqualMatchAndPlaceGoArtistThenTrackThenAlbum, TestRank_TheFirstAlbumComesBeforeTheSecondTrack, TestRank_WhenNoResultHoldsEveryTypedWordAllAreKeptInYouTubesOrder, TestRank_WithinOneMatchYouTubesOrderOfEachKindDecides, TestSearchSettings_ProviderResultsAreCachedForTheConfiguredTTL, TestSearch_ActivityHearsOfEachStoredSearch, TestSearch_WithRedisARepeatedSearchDoesNotAskAProviderThatAnswered, TestSearch_WithRedisFillsMissingArtworkThroughTheChain, TestSearch_WithoutADatabaseOrRedisStillAnswers, TestUnreleased_AsksOnlyTheSourcesThatAreOn |
| recall | find.Copies | find.Copies | TestContent_EachSwitchedOnProviderServesItsJobs, TestEnrichment_AsksArtworkProvidersInChainOrder, TestEnrichment_WithoutAMusicBrainzUserAgentAsksNoProvider, TestFind_AFailedSourceIsAProviderError, TestFind_AFailingStoreStillAnswersWhatYouTubeFound, TestFind_AMissingQueryIsQRequired, TestFind_AQueryOfOnlySpacesIsQRequired, TestFind_AQueryOfTwoHundredAndOneCharactersIsAnInvalidParam, TestFind_ARefusedSourceIsAProviderRateLimit, TestFind_ASearchOverTheUsersLimitIsRateLimited, TestFind_AStoredAlbumAnswersWithItsMusicBrainzYearAndCover, TestFind_ATimedOutSourceIsAProviderTimeoutNotAnEmptyAnswer, TestFind_AnswersTheTopResultAndASectionPerKindForATypedQuery, TestFind_EachFoundItemCarriesTheKeysTheLibraryAndFavouritesMatch, TestFind_NothingFoundIsAnEmptyAnswerNotAnError, TestFind_TheStoreFillsTheCopiesBeforeRankingAndRemembersTheSlate, TestProviderCalls_UseTheProviderTimeoutAndChartsTheChartTimeout, TestSearchSettings_ProviderResultsAreCachedForTheConfiguredTTL, TestSearch_ActivityHearsOfEachStoredSearch, TestSearch_WithRedisARepeatedSearchDoesNotAskAProviderThatAnswered, TestSearch_WithRedisFillsMissingArtworkThroughTheChain, TestSearch_WithoutADatabaseOrRedisStillAnswers, TestUnreleased_AsksOnlyTheSourcesThatAreOn |
| rank | find.Copies | find.Ranked | TestContent_EachSwitchedOnProviderServesItsJobs, TestEnrichment_AsksArtworkProvidersInChainOrder, TestEnrichment_WithoutAMusicBrainzUserAgentAsksNoProvider, TestFind_AFailedSourceIsAProviderError, TestFind_AFailingStoreStillAnswersWhatYouTubeFound, TestFind_AMissingQueryIsQRequired, TestFind_AQueryOfOnlySpacesIsQRequired, TestFind_AQueryOfTwoHundredAndOneCharactersIsAnInvalidParam, TestFind_ARefusedSourceIsAProviderRateLimit, TestFind_ASearchOverTheUsersLimitIsRateLimited, TestFind_AStoredAlbumAnswersWithItsMusicBrainzYearAndCover, TestFind_ATimedOutSourceIsAProviderTimeoutNotAnEmptyAnswer, TestFind_AnswersTheTopResultAndASectionPerKindForATypedQuery, TestFind_EachFoundItemCarriesTheKeysTheLibraryAndFavouritesMatch, TestFind_NothingFoundIsAnEmptyAnswerNotAnError, TestFind_TheStoreFillsTheCopiesBeforeRankingAndRemembersTheSlate, TestProviderCalls_UseTheProviderTimeoutAndChartsTheChartTimeout, TestRank_AResultWhoseTitleAndArtistAreTheWholeQueryComesBeforeOneThatOnlyHoldsItsWords, TestRank_AResultWithoutEveryTypedWordIsDroppedWhenOthersHaveThemAll, TestRank_ResultsOfEqualMatchAndPlaceGoArtistThenTrackThenAlbum, TestRank_TheFirstAlbumComesBeforeTheSecondTrack, TestRank_WhenNoResultHoldsEveryTypedWordAllAreKeptInYouTubesOrder, TestRank_WithinOneMatchYouTubesOrderOfEachKindDecides, TestSearchSettings_ProviderResultsAreCachedForTheConfiguredTTL, TestSearch_ActivityHearsOfEachStoredSearch, TestSearch_WithRedisARepeatedSearchDoesNotAskAProviderThatAnswered, TestSearch_WithRedisFillsMissingArtworkThroughTheChain, TestSearch_WithoutADatabaseOrRedisStillAnswers, TestUnreleased_AsksOnlyTheSourcesThatAreOn |
| slate | find.Ranked | find.Slate | TestContent_EachSwitchedOnProviderServesItsJobs, TestEnrichment_AsksArtworkProvidersInChainOrder, TestEnrichment_WithoutAMusicBrainzUserAgentAsksNoProvider, TestFind_AFailedSourceIsAProviderError, TestFind_AFailingStoreStillAnswersWhatYouTubeFound, TestFind_AMissingQueryIsQRequired, TestFind_AQueryOfOnlySpacesIsQRequired, TestFind_AQueryOfTwoHundredAndOneCharactersIsAnInvalidParam, TestFind_ARefusedSourceIsAProviderRateLimit, TestFind_ASearchOverTheUsersLimitIsRateLimited, TestFind_AStoredAlbumAnswersWithItsMusicBrainzYearAndCover, TestFind_ATimedOutSourceIsAProviderTimeoutNotAnEmptyAnswer, TestFind_AnswersTheTopResultAndASectionPerKindForATypedQuery, TestFind_EachFoundItemCarriesTheKeysTheLibraryAndFavouritesMatch, TestFind_NothingFoundIsAnEmptyAnswerNotAnError, TestFind_TheStoreFillsTheCopiesBeforeRankingAndRemembersTheSlate, TestNewSlate_ASectionShowsTenAndSaysThereIsMore, TestNewSlate_NothingFoundHasNoTopAndNoSection, TestNewSlate_TheFirstResultIsOnTopAndTheRestFormOneSectionPerKindInTheOrderTheyFirstAppear, TestProviderCalls_UseTheProviderTimeoutAndChartsTheChartTimeout, TestSearchSettings_ProviderResultsAreCachedForTheConfiguredTTL, TestSearch_ActivityHearsOfEachStoredSearch, TestSearch_WithRedisARepeatedSearchDoesNotAskAProviderThatAnswered, TestSearch_WithRedisFillsMissingArtworkThroughTheChain, TestSearch_WithoutADatabaseOrRedisStillAnswers, TestUnreleased_AsksOnlyTheSourcesThatAreOn |
| remember | find.Slate | find.Slate | TestContent_EachSwitchedOnProviderServesItsJobs, TestEnrichment_AsksArtworkProvidersInChainOrder, TestEnrichment_WithoutAMusicBrainzUserAgentAsksNoProvider, TestFind_AFailedSourceIsAProviderError, TestFind_AFailingStoreStillAnswersWhatYouTubeFound, TestFind_AMissingQueryIsQRequired, TestFind_AQueryOfOnlySpacesIsQRequired, TestFind_AQueryOfTwoHundredAndOneCharactersIsAnInvalidParam, TestFind_ARefusedSourceIsAProviderRateLimit, TestFind_ASearchOverTheUsersLimitIsRateLimited, TestFind_AStoredAlbumAnswersWithItsMusicBrainzYearAndCover, TestFind_ATimedOutSourceIsAProviderTimeoutNotAnEmptyAnswer, TestFind_AnswersTheTopResultAndASectionPerKindForATypedQuery, TestFind_EachFoundItemCarriesTheKeysTheLibraryAndFavouritesMatch, TestFind_NothingFoundIsAnEmptyAnswerNotAnError, TestFind_TheStoreFillsTheCopiesBeforeRankingAndRemembersTheSlate, TestProviderCalls_UseTheProviderTimeoutAndChartsTheChartTimeout, TestSearchSettings_ProviderResultsAreCachedForTheConfiguredTTL, TestSearch_ActivityHearsOfEachStoredSearch, TestSearch_WithRedisARepeatedSearchDoesNotAskAProviderThatAnswered, TestSearch_WithRedisFillsMissingArtworkThroughTheChain, TestSearch_WithoutADatabaseOrRedisStillAnswers, TestUnreleased_AsksOnlyTheSourcesThatAreOn |
