//go:build !fake

// Made by tools/stubs.py. Each function jumps to where partsFind found it.
.data
.balign 8
.globl venus_parts
venus_parts:
	.quad 1f, __imp_SherpaOfflinePunctuationAddPunct
.section .rdata,"dr"
1:	.asciz "SherpaOfflinePunctuationAddPunct"
.data
	.quad 1f, __imp_SherpaOfflinePunctuationFreeText
.section .rdata,"dr"
1:	.asciz "SherpaOfflinePunctuationFreeText"
.data
	.quad 1f, __imp_SherpaOnnxAcceptWaveformOffline
.section .rdata,"dr"
1:	.asciz "SherpaOnnxAcceptWaveformOffline"
.data
	.quad 1f, __imp_SherpaOnnxAudioTaggingCompute
.section .rdata,"dr"
1:	.asciz "SherpaOnnxAudioTaggingCompute"
.data
	.quad 1f, __imp_SherpaOnnxAudioTaggingCreateOfflineStream
.section .rdata,"dr"
1:	.asciz "SherpaOnnxAudioTaggingCreateOfflineStream"
.data
	.quad 1f, __imp_SherpaOnnxAudioTaggingFreeResults
.section .rdata,"dr"
1:	.asciz "SherpaOnnxAudioTaggingFreeResults"
.data
	.quad 1f, __imp_SherpaOnnxCircularBufferFree
.section .rdata,"dr"
1:	.asciz "SherpaOnnxCircularBufferFree"
.data
	.quad 1f, __imp_SherpaOnnxCircularBufferGet
.section .rdata,"dr"
1:	.asciz "SherpaOnnxCircularBufferGet"
.data
	.quad 1f, __imp_SherpaOnnxCircularBufferHead
.section .rdata,"dr"
1:	.asciz "SherpaOnnxCircularBufferHead"
.data
	.quad 1f, __imp_SherpaOnnxCircularBufferPop
.section .rdata,"dr"
1:	.asciz "SherpaOnnxCircularBufferPop"
.data
	.quad 1f, __imp_SherpaOnnxCircularBufferPush
.section .rdata,"dr"
1:	.asciz "SherpaOnnxCircularBufferPush"
.data
	.quad 1f, __imp_SherpaOnnxCircularBufferReset
.section .rdata,"dr"
1:	.asciz "SherpaOnnxCircularBufferReset"
.data
	.quad 1f, __imp_SherpaOnnxCircularBufferSize
.section .rdata,"dr"
1:	.asciz "SherpaOnnxCircularBufferSize"
.data
	.quad 1f, __imp_SherpaOnnxCreateAudioTagging
.section .rdata,"dr"
1:	.asciz "SherpaOnnxCreateAudioTagging"
.data
	.quad 1f, __imp_SherpaOnnxCreateCircularBuffer
.section .rdata,"dr"
1:	.asciz "SherpaOnnxCreateCircularBuffer"
.data
	.quad 1f, __imp_SherpaOnnxCreateKeywordSpotter
.section .rdata,"dr"
1:	.asciz "SherpaOnnxCreateKeywordSpotter"
.data
	.quad 1f, __imp_SherpaOnnxCreateKeywordStream
.section .rdata,"dr"
1:	.asciz "SherpaOnnxCreateKeywordStream"
.data
	.quad 1f, __imp_SherpaOnnxCreateKeywordStreamWithKeywords
.section .rdata,"dr"
1:	.asciz "SherpaOnnxCreateKeywordStreamWithKeywords"
.data
	.quad 1f, __imp_SherpaOnnxCreateOfflinePunctuation
.section .rdata,"dr"
1:	.asciz "SherpaOnnxCreateOfflinePunctuation"
.data
	.quad 1f, __imp_SherpaOnnxCreateOfflineRecognizer
.section .rdata,"dr"
1:	.asciz "SherpaOnnxCreateOfflineRecognizer"
.data
	.quad 1f, __imp_SherpaOnnxCreateOfflineSourceSeparation
.section .rdata,"dr"
1:	.asciz "SherpaOnnxCreateOfflineSourceSeparation"
.data
	.quad 1f, __imp_SherpaOnnxCreateOfflineSpeakerDiarization
.section .rdata,"dr"
1:	.asciz "SherpaOnnxCreateOfflineSpeakerDiarization"
.data
	.quad 1f, __imp_SherpaOnnxCreateOfflineSpeechDenoiser
.section .rdata,"dr"
1:	.asciz "SherpaOnnxCreateOfflineSpeechDenoiser"
.data
	.quad 1f, __imp_SherpaOnnxCreateOfflineStream
.section .rdata,"dr"
1:	.asciz "SherpaOnnxCreateOfflineStream"
.data
	.quad 1f, __imp_SherpaOnnxCreateOfflineTts
.section .rdata,"dr"
1:	.asciz "SherpaOnnxCreateOfflineTts"
.data
	.quad 1f, __imp_SherpaOnnxCreateOnlinePunctuation
.section .rdata,"dr"
1:	.asciz "SherpaOnnxCreateOnlinePunctuation"
.data
	.quad 1f, __imp_SherpaOnnxCreateOnlineRecognizer
.section .rdata,"dr"
1:	.asciz "SherpaOnnxCreateOnlineRecognizer"
.data
	.quad 1f, __imp_SherpaOnnxCreateOnlineSpeechDenoiser
.section .rdata,"dr"
1:	.asciz "SherpaOnnxCreateOnlineSpeechDenoiser"
.data
	.quad 1f, __imp_SherpaOnnxCreateOnlineStream
.section .rdata,"dr"
1:	.asciz "SherpaOnnxCreateOnlineStream"
.data
	.quad 1f, __imp_SherpaOnnxCreateSpeakerEmbeddingExtractor
.section .rdata,"dr"
1:	.asciz "SherpaOnnxCreateSpeakerEmbeddingExtractor"
.data
	.quad 1f, __imp_SherpaOnnxCreateSpeakerEmbeddingManager
.section .rdata,"dr"
1:	.asciz "SherpaOnnxCreateSpeakerEmbeddingManager"
.data
	.quad 1f, __imp_SherpaOnnxCreateSpokenLanguageIdentification
.section .rdata,"dr"
1:	.asciz "SherpaOnnxCreateSpokenLanguageIdentification"
.data
	.quad 1f, __imp_SherpaOnnxCreateVoiceActivityDetector
.section .rdata,"dr"
1:	.asciz "SherpaOnnxCreateVoiceActivityDetector"
.data
	.quad 1f, __imp_SherpaOnnxDecodeKeywordStream
.section .rdata,"dr"
1:	.asciz "SherpaOnnxDecodeKeywordStream"
.data
	.quad 1f, __imp_SherpaOnnxDecodeMultipleOfflineStreams
.section .rdata,"dr"
1:	.asciz "SherpaOnnxDecodeMultipleOfflineStreams"
.data
	.quad 1f, __imp_SherpaOnnxDecodeMultipleOnlineStreams
.section .rdata,"dr"
1:	.asciz "SherpaOnnxDecodeMultipleOnlineStreams"
.data
	.quad 1f, __imp_SherpaOnnxDecodeOfflineStream
.section .rdata,"dr"
1:	.asciz "SherpaOnnxDecodeOfflineStream"
.data
	.quad 1f, __imp_SherpaOnnxDecodeOnlineStream
.section .rdata,"dr"
1:	.asciz "SherpaOnnxDecodeOnlineStream"
.data
	.quad 1f, __imp_SherpaOnnxDestroyAudioTagging
.section .rdata,"dr"
1:	.asciz "SherpaOnnxDestroyAudioTagging"
.data
	.quad 1f, __imp_SherpaOnnxDestroyCircularBuffer
.section .rdata,"dr"
1:	.asciz "SherpaOnnxDestroyCircularBuffer"
.data
	.quad 1f, __imp_SherpaOnnxDestroyDenoisedAudio
.section .rdata,"dr"
1:	.asciz "SherpaOnnxDestroyDenoisedAudio"
.data
	.quad 1f, __imp_SherpaOnnxDestroyKeywordResult
.section .rdata,"dr"
1:	.asciz "SherpaOnnxDestroyKeywordResult"
.data
	.quad 1f, __imp_SherpaOnnxDestroyKeywordSpotter
.section .rdata,"dr"
1:	.asciz "SherpaOnnxDestroyKeywordSpotter"
.data
	.quad 1f, __imp_SherpaOnnxDestroyOfflinePunctuation
.section .rdata,"dr"
1:	.asciz "SherpaOnnxDestroyOfflinePunctuation"
.data
	.quad 1f, __imp_SherpaOnnxDestroyOfflineRecognizer
.section .rdata,"dr"
1:	.asciz "SherpaOnnxDestroyOfflineRecognizer"
.data
	.quad 1f, __imp_SherpaOnnxDestroyOfflineRecognizerResult
.section .rdata,"dr"
1:	.asciz "SherpaOnnxDestroyOfflineRecognizerResult"
.data
	.quad 1f, __imp_SherpaOnnxDestroyOfflineSourceSeparation
.section .rdata,"dr"
1:	.asciz "SherpaOnnxDestroyOfflineSourceSeparation"
.data
	.quad 1f, __imp_SherpaOnnxDestroyOfflineSpeakerDiarization
.section .rdata,"dr"
1:	.asciz "SherpaOnnxDestroyOfflineSpeakerDiarization"
.data
	.quad 1f, __imp_SherpaOnnxDestroyOfflineSpeechDenoiser
.section .rdata,"dr"
1:	.asciz "SherpaOnnxDestroyOfflineSpeechDenoiser"
.data
	.quad 1f, __imp_SherpaOnnxDestroyOfflineStream
.section .rdata,"dr"
1:	.asciz "SherpaOnnxDestroyOfflineStream"
.data
	.quad 1f, __imp_SherpaOnnxDestroyOfflineTts
.section .rdata,"dr"
1:	.asciz "SherpaOnnxDestroyOfflineTts"
.data
	.quad 1f, __imp_SherpaOnnxDestroyOfflineTtsGeneratedAudio
.section .rdata,"dr"
1:	.asciz "SherpaOnnxDestroyOfflineTtsGeneratedAudio"
.data
	.quad 1f, __imp_SherpaOnnxDestroyOnlinePunctuation
.section .rdata,"dr"
1:	.asciz "SherpaOnnxDestroyOnlinePunctuation"
.data
	.quad 1f, __imp_SherpaOnnxDestroyOnlineRecognizer
.section .rdata,"dr"
1:	.asciz "SherpaOnnxDestroyOnlineRecognizer"
.data
	.quad 1f, __imp_SherpaOnnxDestroyOnlineRecognizerResult
.section .rdata,"dr"
1:	.asciz "SherpaOnnxDestroyOnlineRecognizerResult"
.data
	.quad 1f, __imp_SherpaOnnxDestroyOnlineSpeechDenoiser
.section .rdata,"dr"
1:	.asciz "SherpaOnnxDestroyOnlineSpeechDenoiser"
.data
	.quad 1f, __imp_SherpaOnnxDestroyOnlineStream
.section .rdata,"dr"
1:	.asciz "SherpaOnnxDestroyOnlineStream"
.data
	.quad 1f, __imp_SherpaOnnxDestroySourceSeparationOutput
.section .rdata,"dr"
1:	.asciz "SherpaOnnxDestroySourceSeparationOutput"
.data
	.quad 1f, __imp_SherpaOnnxDestroySpeakerEmbeddingExtractor
.section .rdata,"dr"
1:	.asciz "SherpaOnnxDestroySpeakerEmbeddingExtractor"
.data
	.quad 1f, __imp_SherpaOnnxDestroySpeakerEmbeddingManager
.section .rdata,"dr"
1:	.asciz "SherpaOnnxDestroySpeakerEmbeddingManager"
.data
	.quad 1f, __imp_SherpaOnnxDestroySpeechSegment
.section .rdata,"dr"
1:	.asciz "SherpaOnnxDestroySpeechSegment"
.data
	.quad 1f, __imp_SherpaOnnxDestroySpokenLanguageIdentification
.section .rdata,"dr"
1:	.asciz "SherpaOnnxDestroySpokenLanguageIdentification"
.data
	.quad 1f, __imp_SherpaOnnxDestroySpokenLanguageIdentificationResult
.section .rdata,"dr"
1:	.asciz "SherpaOnnxDestroySpokenLanguageIdentificationResult"
.data
	.quad 1f, __imp_SherpaOnnxDestroyVoiceActivityDetector
.section .rdata,"dr"
1:	.asciz "SherpaOnnxDestroyVoiceActivityDetector"
.data
	.quad 1f, __imp_SherpaOnnxFreeMultiChannelWave
.section .rdata,"dr"
1:	.asciz "SherpaOnnxFreeMultiChannelWave"
.data
	.quad 1f, __imp_SherpaOnnxFreeWave
.section .rdata,"dr"
1:	.asciz "SherpaOnnxFreeWave"
.data
	.quad 1f, __imp_SherpaOnnxGetGitDate
.section .rdata,"dr"
1:	.asciz "SherpaOnnxGetGitDate"
.data
	.quad 1f, __imp_SherpaOnnxGetGitSha1
.section .rdata,"dr"
1:	.asciz "SherpaOnnxGetGitSha1"
.data
	.quad 1f, __imp_SherpaOnnxGetKeywordResult
.section .rdata,"dr"
1:	.asciz "SherpaOnnxGetKeywordResult"
.data
	.quad 1f, __imp_SherpaOnnxGetOfflineStreamResult
.section .rdata,"dr"
1:	.asciz "SherpaOnnxGetOfflineStreamResult"
.data
	.quad 1f, __imp_SherpaOnnxGetOnlineStreamResult
.section .rdata,"dr"
1:	.asciz "SherpaOnnxGetOnlineStreamResult"
.data
	.quad 1f, __imp_SherpaOnnxGetOnnxruntimeVersionStr
.section .rdata,"dr"
1:	.asciz "SherpaOnnxGetOnnxruntimeVersionStr"
.data
	.quad 1f, __imp_SherpaOnnxGetVersionStr
.section .rdata,"dr"
1:	.asciz "SherpaOnnxGetVersionStr"
.data
	.quad 1f, __imp_SherpaOnnxIsKeywordStreamReady
.section .rdata,"dr"
1:	.asciz "SherpaOnnxIsKeywordStreamReady"
.data
	.quad 1f, __imp_SherpaOnnxIsOnlineStreamReady
.section .rdata,"dr"
1:	.asciz "SherpaOnnxIsOnlineStreamReady"
.data
	.quad 1f, __imp_SherpaOnnxOfflineRecognizerSetConfig
.section .rdata,"dr"
1:	.asciz "SherpaOnnxOfflineRecognizerSetConfig"
.data
	.quad 1f, __imp_SherpaOnnxOfflineSourceSeparationProcess
.section .rdata,"dr"
1:	.asciz "SherpaOnnxOfflineSourceSeparationProcess"
.data
	.quad 1f, __imp_SherpaOnnxOfflineSpeakerDiarizationDestroyResult
.section .rdata,"dr"
1:	.asciz "SherpaOnnxOfflineSpeakerDiarizationDestroyResult"
.data
	.quad 1f, __imp_SherpaOnnxOfflineSpeakerDiarizationDestroySegment
.section .rdata,"dr"
1:	.asciz "SherpaOnnxOfflineSpeakerDiarizationDestroySegment"
.data
	.quad 1f, __imp_SherpaOnnxOfflineSpeakerDiarizationGetSampleRate
.section .rdata,"dr"
1:	.asciz "SherpaOnnxOfflineSpeakerDiarizationGetSampleRate"
.data
	.quad 1f, __imp_SherpaOnnxOfflineSpeakerDiarizationProcess
.section .rdata,"dr"
1:	.asciz "SherpaOnnxOfflineSpeakerDiarizationProcess"
.data
	.quad 1f, __imp_SherpaOnnxOfflineSpeakerDiarizationResultGetNumSegments
.section .rdata,"dr"
1:	.asciz "SherpaOnnxOfflineSpeakerDiarizationResultGetNumSegments"
.data
	.quad 1f, __imp_SherpaOnnxOfflineSpeakerDiarizationResultSortByStartTime
.section .rdata,"dr"
1:	.asciz "SherpaOnnxOfflineSpeakerDiarizationResultSortByStartTime"
.data
	.quad 1f, __imp_SherpaOnnxOfflineSpeakerDiarizationSetConfig
.section .rdata,"dr"
1:	.asciz "SherpaOnnxOfflineSpeakerDiarizationSetConfig"
.data
	.quad 1f, __imp_SherpaOnnxOfflineSpeechDenoiserGetSampleRate
.section .rdata,"dr"
1:	.asciz "SherpaOnnxOfflineSpeechDenoiserGetSampleRate"
.data
	.quad 1f, __imp_SherpaOnnxOfflineSpeechDenoiserRun
.section .rdata,"dr"
1:	.asciz "SherpaOnnxOfflineSpeechDenoiserRun"
.data
	.quad 1f, __imp_SherpaOnnxOfflineStreamGetOption
.section .rdata,"dr"
1:	.asciz "SherpaOnnxOfflineStreamGetOption"
.data
	.quad 1f, __imp_SherpaOnnxOfflineStreamHasOption
.section .rdata,"dr"
1:	.asciz "SherpaOnnxOfflineStreamHasOption"
.data
	.quad 1f, __imp_SherpaOnnxOfflineStreamSetOption
.section .rdata,"dr"
1:	.asciz "SherpaOnnxOfflineStreamSetOption"
.data
	.quad 1f, __imp_SherpaOnnxOfflineTtsGenerateWithConfig
.section .rdata,"dr"
1:	.asciz "SherpaOnnxOfflineTtsGenerateWithConfig"
.data
	.quad 1f, __imp_SherpaOnnxOfflineTtsNumSpeakers
.section .rdata,"dr"
1:	.asciz "SherpaOnnxOfflineTtsNumSpeakers"
.data
	.quad 1f, __imp_SherpaOnnxOfflineTtsSampleRate
.section .rdata,"dr"
1:	.asciz "SherpaOnnxOfflineTtsSampleRate"
.data
	.quad 1f, __imp_SherpaOnnxOnlinePunctuationAddPunct
.section .rdata,"dr"
1:	.asciz "SherpaOnnxOnlinePunctuationAddPunct"
.data
	.quad 1f, __imp_SherpaOnnxOnlinePunctuationFreeText
.section .rdata,"dr"
1:	.asciz "SherpaOnnxOnlinePunctuationFreeText"
.data
	.quad 1f, __imp_SherpaOnnxOnlineSpeechDenoiserFlush
.section .rdata,"dr"
1:	.asciz "SherpaOnnxOnlineSpeechDenoiserFlush"
.data
	.quad 1f, __imp_SherpaOnnxOnlineSpeechDenoiserGetFrameShiftInSamples
.section .rdata,"dr"
1:	.asciz "SherpaOnnxOnlineSpeechDenoiserGetFrameShiftInSamples"
.data
	.quad 1f, __imp_SherpaOnnxOnlineSpeechDenoiserGetSampleRate
.section .rdata,"dr"
1:	.asciz "SherpaOnnxOnlineSpeechDenoiserGetSampleRate"
.data
	.quad 1f, __imp_SherpaOnnxOnlineSpeechDenoiserReset
.section .rdata,"dr"
1:	.asciz "SherpaOnnxOnlineSpeechDenoiserReset"
.data
	.quad 1f, __imp_SherpaOnnxOnlineSpeechDenoiserRun
.section .rdata,"dr"
1:	.asciz "SherpaOnnxOnlineSpeechDenoiserRun"
.data
	.quad 1f, __imp_SherpaOnnxOnlineStreamAcceptWaveform
.section .rdata,"dr"
1:	.asciz "SherpaOnnxOnlineStreamAcceptWaveform"
.data
	.quad 1f, __imp_SherpaOnnxOnlineStreamGetOption
.section .rdata,"dr"
1:	.asciz "SherpaOnnxOnlineStreamGetOption"
.data
	.quad 1f, __imp_SherpaOnnxOnlineStreamHasOption
.section .rdata,"dr"
1:	.asciz "SherpaOnnxOnlineStreamHasOption"
.data
	.quad 1f, __imp_SherpaOnnxOnlineStreamInputFinished
.section .rdata,"dr"
1:	.asciz "SherpaOnnxOnlineStreamInputFinished"
.data
	.quad 1f, __imp_SherpaOnnxOnlineStreamIsEndpoint
.section .rdata,"dr"
1:	.asciz "SherpaOnnxOnlineStreamIsEndpoint"
.data
	.quad 1f, __imp_SherpaOnnxOnlineStreamReset
.section .rdata,"dr"
1:	.asciz "SherpaOnnxOnlineStreamReset"
.data
	.quad 1f, __imp_SherpaOnnxOnlineStreamSetOption
.section .rdata,"dr"
1:	.asciz "SherpaOnnxOnlineStreamSetOption"
.data
	.quad 1f, __imp_SherpaOnnxReadWave
.section .rdata,"dr"
1:	.asciz "SherpaOnnxReadWave"
.data
	.quad 1f, __imp_SherpaOnnxReadWaveMultiChannel
.section .rdata,"dr"
1:	.asciz "SherpaOnnxReadWaveMultiChannel"
.data
	.quad 1f, __imp_SherpaOnnxResetKeywordStream
.section .rdata,"dr"
1:	.asciz "SherpaOnnxResetKeywordStream"
.data
	.quad 1f, __imp_SherpaOnnxSpeakerEmbeddingExtractorComputeEmbedding
.section .rdata,"dr"
1:	.asciz "SherpaOnnxSpeakerEmbeddingExtractorComputeEmbedding"
.data
	.quad 1f, __imp_SherpaOnnxSpeakerEmbeddingExtractorCreateStream
.section .rdata,"dr"
1:	.asciz "SherpaOnnxSpeakerEmbeddingExtractorCreateStream"
.data
	.quad 1f, __imp_SherpaOnnxSpeakerEmbeddingExtractorDestroyEmbedding
.section .rdata,"dr"
1:	.asciz "SherpaOnnxSpeakerEmbeddingExtractorDestroyEmbedding"
.data
	.quad 1f, __imp_SherpaOnnxSpeakerEmbeddingExtractorDim
.section .rdata,"dr"
1:	.asciz "SherpaOnnxSpeakerEmbeddingExtractorDim"
.data
	.quad 1f, __imp_SherpaOnnxSpeakerEmbeddingExtractorIsReady
.section .rdata,"dr"
1:	.asciz "SherpaOnnxSpeakerEmbeddingExtractorIsReady"
.data
	.quad 1f, __imp_SherpaOnnxSpeakerEmbeddingManagerAdd
.section .rdata,"dr"
1:	.asciz "SherpaOnnxSpeakerEmbeddingManagerAdd"
.data
	.quad 1f, __imp_SherpaOnnxSpeakerEmbeddingManagerAddListFlattened
.section .rdata,"dr"
1:	.asciz "SherpaOnnxSpeakerEmbeddingManagerAddListFlattened"
.data
	.quad 1f, __imp_SherpaOnnxSpeakerEmbeddingManagerContains
.section .rdata,"dr"
1:	.asciz "SherpaOnnxSpeakerEmbeddingManagerContains"
.data
	.quad 1f, __imp_SherpaOnnxSpeakerEmbeddingManagerFreeAllSpeakers
.section .rdata,"dr"
1:	.asciz "SherpaOnnxSpeakerEmbeddingManagerFreeAllSpeakers"
.data
	.quad 1f, __imp_SherpaOnnxSpeakerEmbeddingManagerFreeSearch
.section .rdata,"dr"
1:	.asciz "SherpaOnnxSpeakerEmbeddingManagerFreeSearch"
.data
	.quad 1f, __imp_SherpaOnnxSpeakerEmbeddingManagerGetAllSpeakers
.section .rdata,"dr"
1:	.asciz "SherpaOnnxSpeakerEmbeddingManagerGetAllSpeakers"
.data
	.quad 1f, __imp_SherpaOnnxSpeakerEmbeddingManagerNumSpeakers
.section .rdata,"dr"
1:	.asciz "SherpaOnnxSpeakerEmbeddingManagerNumSpeakers"
.data
	.quad 1f, __imp_SherpaOnnxSpeakerEmbeddingManagerRemove
.section .rdata,"dr"
1:	.asciz "SherpaOnnxSpeakerEmbeddingManagerRemove"
.data
	.quad 1f, __imp_SherpaOnnxSpeakerEmbeddingManagerSearch
.section .rdata,"dr"
1:	.asciz "SherpaOnnxSpeakerEmbeddingManagerSearch"
.data
	.quad 1f, __imp_SherpaOnnxSpeakerEmbeddingManagerVerify
.section .rdata,"dr"
1:	.asciz "SherpaOnnxSpeakerEmbeddingManagerVerify"
.data
	.quad 1f, __imp_SherpaOnnxSpokenLanguageIdentificationCompute
.section .rdata,"dr"
1:	.asciz "SherpaOnnxSpokenLanguageIdentificationCompute"
.data
	.quad 1f, __imp_SherpaOnnxSpokenLanguageIdentificationCreateOfflineStream
.section .rdata,"dr"
1:	.asciz "SherpaOnnxSpokenLanguageIdentificationCreateOfflineStream"
.data
	.quad 1f, __imp_SherpaOnnxVoiceActivityDetectorAcceptWaveform
.section .rdata,"dr"
1:	.asciz "SherpaOnnxVoiceActivityDetectorAcceptWaveform"
.data
	.quad 1f, __imp_SherpaOnnxVoiceActivityDetectorClear
.section .rdata,"dr"
1:	.asciz "SherpaOnnxVoiceActivityDetectorClear"
.data
	.quad 1f, __imp_SherpaOnnxVoiceActivityDetectorDetected
.section .rdata,"dr"
1:	.asciz "SherpaOnnxVoiceActivityDetectorDetected"
.data
	.quad 1f, __imp_SherpaOnnxVoiceActivityDetectorEmpty
.section .rdata,"dr"
1:	.asciz "SherpaOnnxVoiceActivityDetectorEmpty"
.data
	.quad 1f, __imp_SherpaOnnxVoiceActivityDetectorFlush
.section .rdata,"dr"
1:	.asciz "SherpaOnnxVoiceActivityDetectorFlush"
.data
	.quad 1f, __imp_SherpaOnnxVoiceActivityDetectorFront
.section .rdata,"dr"
1:	.asciz "SherpaOnnxVoiceActivityDetectorFront"
.data
	.quad 1f, __imp_SherpaOnnxVoiceActivityDetectorPop
.section .rdata,"dr"
1:	.asciz "SherpaOnnxVoiceActivityDetectorPop"
.data
	.quad 1f, __imp_SherpaOnnxVoiceActivityDetectorReset
.section .rdata,"dr"
1:	.asciz "SherpaOnnxVoiceActivityDetectorReset"
.data
	.quad 1f, __imp_SherpaOnnxWaveFileSize
.section .rdata,"dr"
1:	.asciz "SherpaOnnxWaveFileSize"
.data
	.quad 1f, __imp_SherpaOnnxWriteWave
.section .rdata,"dr"
1:	.asciz "SherpaOnnxWriteWave"
.data
	.quad 1f, __imp_SherpaOnnxWriteWaveMultiChannel
.section .rdata,"dr"
1:	.asciz "SherpaOnnxWriteWaveMultiChannel"
.data
	.quad 1f, __imp_SherpaOnnxWriteWaveToBuffer
.section .rdata,"dr"
1:	.asciz "SherpaOnnxWriteWaveToBuffer"
.data
	.quad 0, 0
.globl __imp_SherpaOfflinePunctuationAddPunct
__imp_SherpaOfflinePunctuationAddPunct:	.quad 0
.globl __imp_SherpaOfflinePunctuationFreeText
__imp_SherpaOfflinePunctuationFreeText:	.quad 0
.globl __imp_SherpaOnnxAcceptWaveformOffline
__imp_SherpaOnnxAcceptWaveformOffline:	.quad 0
.globl __imp_SherpaOnnxAudioTaggingCompute
__imp_SherpaOnnxAudioTaggingCompute:	.quad 0
.globl __imp_SherpaOnnxAudioTaggingCreateOfflineStream
__imp_SherpaOnnxAudioTaggingCreateOfflineStream:	.quad 0
.globl __imp_SherpaOnnxAudioTaggingFreeResults
__imp_SherpaOnnxAudioTaggingFreeResults:	.quad 0
.globl __imp_SherpaOnnxCircularBufferFree
__imp_SherpaOnnxCircularBufferFree:	.quad 0
.globl __imp_SherpaOnnxCircularBufferGet
__imp_SherpaOnnxCircularBufferGet:	.quad 0
.globl __imp_SherpaOnnxCircularBufferHead
__imp_SherpaOnnxCircularBufferHead:	.quad 0
.globl __imp_SherpaOnnxCircularBufferPop
__imp_SherpaOnnxCircularBufferPop:	.quad 0
.globl __imp_SherpaOnnxCircularBufferPush
__imp_SherpaOnnxCircularBufferPush:	.quad 0
.globl __imp_SherpaOnnxCircularBufferReset
__imp_SherpaOnnxCircularBufferReset:	.quad 0
.globl __imp_SherpaOnnxCircularBufferSize
__imp_SherpaOnnxCircularBufferSize:	.quad 0
.globl __imp_SherpaOnnxCreateAudioTagging
__imp_SherpaOnnxCreateAudioTagging:	.quad 0
.globl __imp_SherpaOnnxCreateCircularBuffer
__imp_SherpaOnnxCreateCircularBuffer:	.quad 0
.globl __imp_SherpaOnnxCreateKeywordSpotter
__imp_SherpaOnnxCreateKeywordSpotter:	.quad 0
.globl __imp_SherpaOnnxCreateKeywordStream
__imp_SherpaOnnxCreateKeywordStream:	.quad 0
.globl __imp_SherpaOnnxCreateKeywordStreamWithKeywords
__imp_SherpaOnnxCreateKeywordStreamWithKeywords:	.quad 0
.globl __imp_SherpaOnnxCreateOfflinePunctuation
__imp_SherpaOnnxCreateOfflinePunctuation:	.quad 0
.globl __imp_SherpaOnnxCreateOfflineRecognizer
__imp_SherpaOnnxCreateOfflineRecognizer:	.quad 0
.globl __imp_SherpaOnnxCreateOfflineSourceSeparation
__imp_SherpaOnnxCreateOfflineSourceSeparation:	.quad 0
.globl __imp_SherpaOnnxCreateOfflineSpeakerDiarization
__imp_SherpaOnnxCreateOfflineSpeakerDiarization:	.quad 0
.globl __imp_SherpaOnnxCreateOfflineSpeechDenoiser
__imp_SherpaOnnxCreateOfflineSpeechDenoiser:	.quad 0
.globl __imp_SherpaOnnxCreateOfflineStream
__imp_SherpaOnnxCreateOfflineStream:	.quad 0
.globl __imp_SherpaOnnxCreateOfflineTts
__imp_SherpaOnnxCreateOfflineTts:	.quad 0
.globl __imp_SherpaOnnxCreateOnlinePunctuation
__imp_SherpaOnnxCreateOnlinePunctuation:	.quad 0
.globl __imp_SherpaOnnxCreateOnlineRecognizer
__imp_SherpaOnnxCreateOnlineRecognizer:	.quad 0
.globl __imp_SherpaOnnxCreateOnlineSpeechDenoiser
__imp_SherpaOnnxCreateOnlineSpeechDenoiser:	.quad 0
.globl __imp_SherpaOnnxCreateOnlineStream
__imp_SherpaOnnxCreateOnlineStream:	.quad 0
.globl __imp_SherpaOnnxCreateSpeakerEmbeddingExtractor
__imp_SherpaOnnxCreateSpeakerEmbeddingExtractor:	.quad 0
.globl __imp_SherpaOnnxCreateSpeakerEmbeddingManager
__imp_SherpaOnnxCreateSpeakerEmbeddingManager:	.quad 0
.globl __imp_SherpaOnnxCreateSpokenLanguageIdentification
__imp_SherpaOnnxCreateSpokenLanguageIdentification:	.quad 0
.globl __imp_SherpaOnnxCreateVoiceActivityDetector
__imp_SherpaOnnxCreateVoiceActivityDetector:	.quad 0
.globl __imp_SherpaOnnxDecodeKeywordStream
__imp_SherpaOnnxDecodeKeywordStream:	.quad 0
.globl __imp_SherpaOnnxDecodeMultipleOfflineStreams
__imp_SherpaOnnxDecodeMultipleOfflineStreams:	.quad 0
.globl __imp_SherpaOnnxDecodeMultipleOnlineStreams
__imp_SherpaOnnxDecodeMultipleOnlineStreams:	.quad 0
.globl __imp_SherpaOnnxDecodeOfflineStream
__imp_SherpaOnnxDecodeOfflineStream:	.quad 0
.globl __imp_SherpaOnnxDecodeOnlineStream
__imp_SherpaOnnxDecodeOnlineStream:	.quad 0
.globl __imp_SherpaOnnxDestroyAudioTagging
__imp_SherpaOnnxDestroyAudioTagging:	.quad 0
.globl __imp_SherpaOnnxDestroyCircularBuffer
__imp_SherpaOnnxDestroyCircularBuffer:	.quad 0
.globl __imp_SherpaOnnxDestroyDenoisedAudio
__imp_SherpaOnnxDestroyDenoisedAudio:	.quad 0
.globl __imp_SherpaOnnxDestroyKeywordResult
__imp_SherpaOnnxDestroyKeywordResult:	.quad 0
.globl __imp_SherpaOnnxDestroyKeywordSpotter
__imp_SherpaOnnxDestroyKeywordSpotter:	.quad 0
.globl __imp_SherpaOnnxDestroyOfflinePunctuation
__imp_SherpaOnnxDestroyOfflinePunctuation:	.quad 0
.globl __imp_SherpaOnnxDestroyOfflineRecognizer
__imp_SherpaOnnxDestroyOfflineRecognizer:	.quad 0
.globl __imp_SherpaOnnxDestroyOfflineRecognizerResult
__imp_SherpaOnnxDestroyOfflineRecognizerResult:	.quad 0
.globl __imp_SherpaOnnxDestroyOfflineSourceSeparation
__imp_SherpaOnnxDestroyOfflineSourceSeparation:	.quad 0
.globl __imp_SherpaOnnxDestroyOfflineSpeakerDiarization
__imp_SherpaOnnxDestroyOfflineSpeakerDiarization:	.quad 0
.globl __imp_SherpaOnnxDestroyOfflineSpeechDenoiser
__imp_SherpaOnnxDestroyOfflineSpeechDenoiser:	.quad 0
.globl __imp_SherpaOnnxDestroyOfflineStream
__imp_SherpaOnnxDestroyOfflineStream:	.quad 0
.globl __imp_SherpaOnnxDestroyOfflineTts
__imp_SherpaOnnxDestroyOfflineTts:	.quad 0
.globl __imp_SherpaOnnxDestroyOfflineTtsGeneratedAudio
__imp_SherpaOnnxDestroyOfflineTtsGeneratedAudio:	.quad 0
.globl __imp_SherpaOnnxDestroyOnlinePunctuation
__imp_SherpaOnnxDestroyOnlinePunctuation:	.quad 0
.globl __imp_SherpaOnnxDestroyOnlineRecognizer
__imp_SherpaOnnxDestroyOnlineRecognizer:	.quad 0
.globl __imp_SherpaOnnxDestroyOnlineRecognizerResult
__imp_SherpaOnnxDestroyOnlineRecognizerResult:	.quad 0
.globl __imp_SherpaOnnxDestroyOnlineSpeechDenoiser
__imp_SherpaOnnxDestroyOnlineSpeechDenoiser:	.quad 0
.globl __imp_SherpaOnnxDestroyOnlineStream
__imp_SherpaOnnxDestroyOnlineStream:	.quad 0
.globl __imp_SherpaOnnxDestroySourceSeparationOutput
__imp_SherpaOnnxDestroySourceSeparationOutput:	.quad 0
.globl __imp_SherpaOnnxDestroySpeakerEmbeddingExtractor
__imp_SherpaOnnxDestroySpeakerEmbeddingExtractor:	.quad 0
.globl __imp_SherpaOnnxDestroySpeakerEmbeddingManager
__imp_SherpaOnnxDestroySpeakerEmbeddingManager:	.quad 0
.globl __imp_SherpaOnnxDestroySpeechSegment
__imp_SherpaOnnxDestroySpeechSegment:	.quad 0
.globl __imp_SherpaOnnxDestroySpokenLanguageIdentification
__imp_SherpaOnnxDestroySpokenLanguageIdentification:	.quad 0
.globl __imp_SherpaOnnxDestroySpokenLanguageIdentificationResult
__imp_SherpaOnnxDestroySpokenLanguageIdentificationResult:	.quad 0
.globl __imp_SherpaOnnxDestroyVoiceActivityDetector
__imp_SherpaOnnxDestroyVoiceActivityDetector:	.quad 0
.globl __imp_SherpaOnnxFreeMultiChannelWave
__imp_SherpaOnnxFreeMultiChannelWave:	.quad 0
.globl __imp_SherpaOnnxFreeWave
__imp_SherpaOnnxFreeWave:	.quad 0
.globl __imp_SherpaOnnxGetGitDate
__imp_SherpaOnnxGetGitDate:	.quad 0
.globl __imp_SherpaOnnxGetGitSha1
__imp_SherpaOnnxGetGitSha1:	.quad 0
.globl __imp_SherpaOnnxGetKeywordResult
__imp_SherpaOnnxGetKeywordResult:	.quad 0
.globl __imp_SherpaOnnxGetOfflineStreamResult
__imp_SherpaOnnxGetOfflineStreamResult:	.quad 0
.globl __imp_SherpaOnnxGetOnlineStreamResult
__imp_SherpaOnnxGetOnlineStreamResult:	.quad 0
.globl __imp_SherpaOnnxGetOnnxruntimeVersionStr
__imp_SherpaOnnxGetOnnxruntimeVersionStr:	.quad 0
.globl __imp_SherpaOnnxGetVersionStr
__imp_SherpaOnnxGetVersionStr:	.quad 0
.globl __imp_SherpaOnnxIsKeywordStreamReady
__imp_SherpaOnnxIsKeywordStreamReady:	.quad 0
.globl __imp_SherpaOnnxIsOnlineStreamReady
__imp_SherpaOnnxIsOnlineStreamReady:	.quad 0
.globl __imp_SherpaOnnxOfflineRecognizerSetConfig
__imp_SherpaOnnxOfflineRecognizerSetConfig:	.quad 0
.globl __imp_SherpaOnnxOfflineSourceSeparationProcess
__imp_SherpaOnnxOfflineSourceSeparationProcess:	.quad 0
.globl __imp_SherpaOnnxOfflineSpeakerDiarizationDestroyResult
__imp_SherpaOnnxOfflineSpeakerDiarizationDestroyResult:	.quad 0
.globl __imp_SherpaOnnxOfflineSpeakerDiarizationDestroySegment
__imp_SherpaOnnxOfflineSpeakerDiarizationDestroySegment:	.quad 0
.globl __imp_SherpaOnnxOfflineSpeakerDiarizationGetSampleRate
__imp_SherpaOnnxOfflineSpeakerDiarizationGetSampleRate:	.quad 0
.globl __imp_SherpaOnnxOfflineSpeakerDiarizationProcess
__imp_SherpaOnnxOfflineSpeakerDiarizationProcess:	.quad 0
.globl __imp_SherpaOnnxOfflineSpeakerDiarizationResultGetNumSegments
__imp_SherpaOnnxOfflineSpeakerDiarizationResultGetNumSegments:	.quad 0
.globl __imp_SherpaOnnxOfflineSpeakerDiarizationResultSortByStartTime
__imp_SherpaOnnxOfflineSpeakerDiarizationResultSortByStartTime:	.quad 0
.globl __imp_SherpaOnnxOfflineSpeakerDiarizationSetConfig
__imp_SherpaOnnxOfflineSpeakerDiarizationSetConfig:	.quad 0
.globl __imp_SherpaOnnxOfflineSpeechDenoiserGetSampleRate
__imp_SherpaOnnxOfflineSpeechDenoiserGetSampleRate:	.quad 0
.globl __imp_SherpaOnnxOfflineSpeechDenoiserRun
__imp_SherpaOnnxOfflineSpeechDenoiserRun:	.quad 0
.globl __imp_SherpaOnnxOfflineStreamGetOption
__imp_SherpaOnnxOfflineStreamGetOption:	.quad 0
.globl __imp_SherpaOnnxOfflineStreamHasOption
__imp_SherpaOnnxOfflineStreamHasOption:	.quad 0
.globl __imp_SherpaOnnxOfflineStreamSetOption
__imp_SherpaOnnxOfflineStreamSetOption:	.quad 0
.globl __imp_SherpaOnnxOfflineTtsGenerateWithConfig
__imp_SherpaOnnxOfflineTtsGenerateWithConfig:	.quad 0
.globl __imp_SherpaOnnxOfflineTtsNumSpeakers
__imp_SherpaOnnxOfflineTtsNumSpeakers:	.quad 0
.globl __imp_SherpaOnnxOfflineTtsSampleRate
__imp_SherpaOnnxOfflineTtsSampleRate:	.quad 0
.globl __imp_SherpaOnnxOnlinePunctuationAddPunct
__imp_SherpaOnnxOnlinePunctuationAddPunct:	.quad 0
.globl __imp_SherpaOnnxOnlinePunctuationFreeText
__imp_SherpaOnnxOnlinePunctuationFreeText:	.quad 0
.globl __imp_SherpaOnnxOnlineSpeechDenoiserFlush
__imp_SherpaOnnxOnlineSpeechDenoiserFlush:	.quad 0
.globl __imp_SherpaOnnxOnlineSpeechDenoiserGetFrameShiftInSamples
__imp_SherpaOnnxOnlineSpeechDenoiserGetFrameShiftInSamples:	.quad 0
.globl __imp_SherpaOnnxOnlineSpeechDenoiserGetSampleRate
__imp_SherpaOnnxOnlineSpeechDenoiserGetSampleRate:	.quad 0
.globl __imp_SherpaOnnxOnlineSpeechDenoiserReset
__imp_SherpaOnnxOnlineSpeechDenoiserReset:	.quad 0
.globl __imp_SherpaOnnxOnlineSpeechDenoiserRun
__imp_SherpaOnnxOnlineSpeechDenoiserRun:	.quad 0
.globl __imp_SherpaOnnxOnlineStreamAcceptWaveform
__imp_SherpaOnnxOnlineStreamAcceptWaveform:	.quad 0
.globl __imp_SherpaOnnxOnlineStreamGetOption
__imp_SherpaOnnxOnlineStreamGetOption:	.quad 0
.globl __imp_SherpaOnnxOnlineStreamHasOption
__imp_SherpaOnnxOnlineStreamHasOption:	.quad 0
.globl __imp_SherpaOnnxOnlineStreamInputFinished
__imp_SherpaOnnxOnlineStreamInputFinished:	.quad 0
.globl __imp_SherpaOnnxOnlineStreamIsEndpoint
__imp_SherpaOnnxOnlineStreamIsEndpoint:	.quad 0
.globl __imp_SherpaOnnxOnlineStreamReset
__imp_SherpaOnnxOnlineStreamReset:	.quad 0
.globl __imp_SherpaOnnxOnlineStreamSetOption
__imp_SherpaOnnxOnlineStreamSetOption:	.quad 0
.globl __imp_SherpaOnnxReadWave
__imp_SherpaOnnxReadWave:	.quad 0
.globl __imp_SherpaOnnxReadWaveMultiChannel
__imp_SherpaOnnxReadWaveMultiChannel:	.quad 0
.globl __imp_SherpaOnnxResetKeywordStream
__imp_SherpaOnnxResetKeywordStream:	.quad 0
.globl __imp_SherpaOnnxSpeakerEmbeddingExtractorComputeEmbedding
__imp_SherpaOnnxSpeakerEmbeddingExtractorComputeEmbedding:	.quad 0
.globl __imp_SherpaOnnxSpeakerEmbeddingExtractorCreateStream
__imp_SherpaOnnxSpeakerEmbeddingExtractorCreateStream:	.quad 0
.globl __imp_SherpaOnnxSpeakerEmbeddingExtractorDestroyEmbedding
__imp_SherpaOnnxSpeakerEmbeddingExtractorDestroyEmbedding:	.quad 0
.globl __imp_SherpaOnnxSpeakerEmbeddingExtractorDim
__imp_SherpaOnnxSpeakerEmbeddingExtractorDim:	.quad 0
.globl __imp_SherpaOnnxSpeakerEmbeddingExtractorIsReady
__imp_SherpaOnnxSpeakerEmbeddingExtractorIsReady:	.quad 0
.globl __imp_SherpaOnnxSpeakerEmbeddingManagerAdd
__imp_SherpaOnnxSpeakerEmbeddingManagerAdd:	.quad 0
.globl __imp_SherpaOnnxSpeakerEmbeddingManagerAddListFlattened
__imp_SherpaOnnxSpeakerEmbeddingManagerAddListFlattened:	.quad 0
.globl __imp_SherpaOnnxSpeakerEmbeddingManagerContains
__imp_SherpaOnnxSpeakerEmbeddingManagerContains:	.quad 0
.globl __imp_SherpaOnnxSpeakerEmbeddingManagerFreeAllSpeakers
__imp_SherpaOnnxSpeakerEmbeddingManagerFreeAllSpeakers:	.quad 0
.globl __imp_SherpaOnnxSpeakerEmbeddingManagerFreeSearch
__imp_SherpaOnnxSpeakerEmbeddingManagerFreeSearch:	.quad 0
.globl __imp_SherpaOnnxSpeakerEmbeddingManagerGetAllSpeakers
__imp_SherpaOnnxSpeakerEmbeddingManagerGetAllSpeakers:	.quad 0
.globl __imp_SherpaOnnxSpeakerEmbeddingManagerNumSpeakers
__imp_SherpaOnnxSpeakerEmbeddingManagerNumSpeakers:	.quad 0
.globl __imp_SherpaOnnxSpeakerEmbeddingManagerRemove
__imp_SherpaOnnxSpeakerEmbeddingManagerRemove:	.quad 0
.globl __imp_SherpaOnnxSpeakerEmbeddingManagerSearch
__imp_SherpaOnnxSpeakerEmbeddingManagerSearch:	.quad 0
.globl __imp_SherpaOnnxSpeakerEmbeddingManagerVerify
__imp_SherpaOnnxSpeakerEmbeddingManagerVerify:	.quad 0
.globl __imp_SherpaOnnxSpokenLanguageIdentificationCompute
__imp_SherpaOnnxSpokenLanguageIdentificationCompute:	.quad 0
.globl __imp_SherpaOnnxSpokenLanguageIdentificationCreateOfflineStream
__imp_SherpaOnnxSpokenLanguageIdentificationCreateOfflineStream:	.quad 0
.globl __imp_SherpaOnnxVoiceActivityDetectorAcceptWaveform
__imp_SherpaOnnxVoiceActivityDetectorAcceptWaveform:	.quad 0
.globl __imp_SherpaOnnxVoiceActivityDetectorClear
__imp_SherpaOnnxVoiceActivityDetectorClear:	.quad 0
.globl __imp_SherpaOnnxVoiceActivityDetectorDetected
__imp_SherpaOnnxVoiceActivityDetectorDetected:	.quad 0
.globl __imp_SherpaOnnxVoiceActivityDetectorEmpty
__imp_SherpaOnnxVoiceActivityDetectorEmpty:	.quad 0
.globl __imp_SherpaOnnxVoiceActivityDetectorFlush
__imp_SherpaOnnxVoiceActivityDetectorFlush:	.quad 0
.globl __imp_SherpaOnnxVoiceActivityDetectorFront
__imp_SherpaOnnxVoiceActivityDetectorFront:	.quad 0
.globl __imp_SherpaOnnxVoiceActivityDetectorPop
__imp_SherpaOnnxVoiceActivityDetectorPop:	.quad 0
.globl __imp_SherpaOnnxVoiceActivityDetectorReset
__imp_SherpaOnnxVoiceActivityDetectorReset:	.quad 0
.globl __imp_SherpaOnnxWaveFileSize
__imp_SherpaOnnxWaveFileSize:	.quad 0
.globl __imp_SherpaOnnxWriteWave
__imp_SherpaOnnxWriteWave:	.quad 0
.globl __imp_SherpaOnnxWriteWaveMultiChannel
__imp_SherpaOnnxWriteWaveMultiChannel:	.quad 0
.globl __imp_SherpaOnnxWriteWaveToBuffer
__imp_SherpaOnnxWriteWaveToBuffer:	.quad 0
.text
.globl SherpaOfflinePunctuationAddPunct
.def SherpaOfflinePunctuationAddPunct; .scl 2; .type 32; .endef
SherpaOfflinePunctuationAddPunct:	jmp *__imp_SherpaOfflinePunctuationAddPunct(%rip)
.globl SherpaOfflinePunctuationFreeText
.def SherpaOfflinePunctuationFreeText; .scl 2; .type 32; .endef
SherpaOfflinePunctuationFreeText:	jmp *__imp_SherpaOfflinePunctuationFreeText(%rip)
.globl SherpaOnnxAcceptWaveformOffline
.def SherpaOnnxAcceptWaveformOffline; .scl 2; .type 32; .endef
SherpaOnnxAcceptWaveformOffline:	jmp *__imp_SherpaOnnxAcceptWaveformOffline(%rip)
.globl SherpaOnnxAudioTaggingCompute
.def SherpaOnnxAudioTaggingCompute; .scl 2; .type 32; .endef
SherpaOnnxAudioTaggingCompute:	jmp *__imp_SherpaOnnxAudioTaggingCompute(%rip)
.globl SherpaOnnxAudioTaggingCreateOfflineStream
.def SherpaOnnxAudioTaggingCreateOfflineStream; .scl 2; .type 32; .endef
SherpaOnnxAudioTaggingCreateOfflineStream:	jmp *__imp_SherpaOnnxAudioTaggingCreateOfflineStream(%rip)
.globl SherpaOnnxAudioTaggingFreeResults
.def SherpaOnnxAudioTaggingFreeResults; .scl 2; .type 32; .endef
SherpaOnnxAudioTaggingFreeResults:	jmp *__imp_SherpaOnnxAudioTaggingFreeResults(%rip)
.globl SherpaOnnxCircularBufferFree
.def SherpaOnnxCircularBufferFree; .scl 2; .type 32; .endef
SherpaOnnxCircularBufferFree:	jmp *__imp_SherpaOnnxCircularBufferFree(%rip)
.globl SherpaOnnxCircularBufferGet
.def SherpaOnnxCircularBufferGet; .scl 2; .type 32; .endef
SherpaOnnxCircularBufferGet:	jmp *__imp_SherpaOnnxCircularBufferGet(%rip)
.globl SherpaOnnxCircularBufferHead
.def SherpaOnnxCircularBufferHead; .scl 2; .type 32; .endef
SherpaOnnxCircularBufferHead:	jmp *__imp_SherpaOnnxCircularBufferHead(%rip)
.globl SherpaOnnxCircularBufferPop
.def SherpaOnnxCircularBufferPop; .scl 2; .type 32; .endef
SherpaOnnxCircularBufferPop:	jmp *__imp_SherpaOnnxCircularBufferPop(%rip)
.globl SherpaOnnxCircularBufferPush
.def SherpaOnnxCircularBufferPush; .scl 2; .type 32; .endef
SherpaOnnxCircularBufferPush:	jmp *__imp_SherpaOnnxCircularBufferPush(%rip)
.globl SherpaOnnxCircularBufferReset
.def SherpaOnnxCircularBufferReset; .scl 2; .type 32; .endef
SherpaOnnxCircularBufferReset:	jmp *__imp_SherpaOnnxCircularBufferReset(%rip)
.globl SherpaOnnxCircularBufferSize
.def SherpaOnnxCircularBufferSize; .scl 2; .type 32; .endef
SherpaOnnxCircularBufferSize:	jmp *__imp_SherpaOnnxCircularBufferSize(%rip)
.globl SherpaOnnxCreateAudioTagging
.def SherpaOnnxCreateAudioTagging; .scl 2; .type 32; .endef
SherpaOnnxCreateAudioTagging:	jmp *__imp_SherpaOnnxCreateAudioTagging(%rip)
.globl SherpaOnnxCreateCircularBuffer
.def SherpaOnnxCreateCircularBuffer; .scl 2; .type 32; .endef
SherpaOnnxCreateCircularBuffer:	jmp *__imp_SherpaOnnxCreateCircularBuffer(%rip)
.globl SherpaOnnxCreateKeywordSpotter
.def SherpaOnnxCreateKeywordSpotter; .scl 2; .type 32; .endef
SherpaOnnxCreateKeywordSpotter:	jmp *__imp_SherpaOnnxCreateKeywordSpotter(%rip)
.globl SherpaOnnxCreateKeywordStream
.def SherpaOnnxCreateKeywordStream; .scl 2; .type 32; .endef
SherpaOnnxCreateKeywordStream:	jmp *__imp_SherpaOnnxCreateKeywordStream(%rip)
.globl SherpaOnnxCreateKeywordStreamWithKeywords
.def SherpaOnnxCreateKeywordStreamWithKeywords; .scl 2; .type 32; .endef
SherpaOnnxCreateKeywordStreamWithKeywords:	jmp *__imp_SherpaOnnxCreateKeywordStreamWithKeywords(%rip)
.globl SherpaOnnxCreateOfflinePunctuation
.def SherpaOnnxCreateOfflinePunctuation; .scl 2; .type 32; .endef
SherpaOnnxCreateOfflinePunctuation:	jmp *__imp_SherpaOnnxCreateOfflinePunctuation(%rip)
.globl SherpaOnnxCreateOfflineRecognizer
.def SherpaOnnxCreateOfflineRecognizer; .scl 2; .type 32; .endef
SherpaOnnxCreateOfflineRecognizer:	jmp *__imp_SherpaOnnxCreateOfflineRecognizer(%rip)
.globl SherpaOnnxCreateOfflineSourceSeparation
.def SherpaOnnxCreateOfflineSourceSeparation; .scl 2; .type 32; .endef
SherpaOnnxCreateOfflineSourceSeparation:	jmp *__imp_SherpaOnnxCreateOfflineSourceSeparation(%rip)
.globl SherpaOnnxCreateOfflineSpeakerDiarization
.def SherpaOnnxCreateOfflineSpeakerDiarization; .scl 2; .type 32; .endef
SherpaOnnxCreateOfflineSpeakerDiarization:	jmp *__imp_SherpaOnnxCreateOfflineSpeakerDiarization(%rip)
.globl SherpaOnnxCreateOfflineSpeechDenoiser
.def SherpaOnnxCreateOfflineSpeechDenoiser; .scl 2; .type 32; .endef
SherpaOnnxCreateOfflineSpeechDenoiser:	jmp *__imp_SherpaOnnxCreateOfflineSpeechDenoiser(%rip)
.globl SherpaOnnxCreateOfflineStream
.def SherpaOnnxCreateOfflineStream; .scl 2; .type 32; .endef
SherpaOnnxCreateOfflineStream:	jmp *__imp_SherpaOnnxCreateOfflineStream(%rip)
.globl SherpaOnnxCreateOfflineTts
.def SherpaOnnxCreateOfflineTts; .scl 2; .type 32; .endef
SherpaOnnxCreateOfflineTts:	jmp *__imp_SherpaOnnxCreateOfflineTts(%rip)
.globl SherpaOnnxCreateOnlinePunctuation
.def SherpaOnnxCreateOnlinePunctuation; .scl 2; .type 32; .endef
SherpaOnnxCreateOnlinePunctuation:	jmp *__imp_SherpaOnnxCreateOnlinePunctuation(%rip)
.globl SherpaOnnxCreateOnlineRecognizer
.def SherpaOnnxCreateOnlineRecognizer; .scl 2; .type 32; .endef
SherpaOnnxCreateOnlineRecognizer:	jmp *__imp_SherpaOnnxCreateOnlineRecognizer(%rip)
.globl SherpaOnnxCreateOnlineSpeechDenoiser
.def SherpaOnnxCreateOnlineSpeechDenoiser; .scl 2; .type 32; .endef
SherpaOnnxCreateOnlineSpeechDenoiser:	jmp *__imp_SherpaOnnxCreateOnlineSpeechDenoiser(%rip)
.globl SherpaOnnxCreateOnlineStream
.def SherpaOnnxCreateOnlineStream; .scl 2; .type 32; .endef
SherpaOnnxCreateOnlineStream:	jmp *__imp_SherpaOnnxCreateOnlineStream(%rip)
.globl SherpaOnnxCreateSpeakerEmbeddingExtractor
.def SherpaOnnxCreateSpeakerEmbeddingExtractor; .scl 2; .type 32; .endef
SherpaOnnxCreateSpeakerEmbeddingExtractor:	jmp *__imp_SherpaOnnxCreateSpeakerEmbeddingExtractor(%rip)
.globl SherpaOnnxCreateSpeakerEmbeddingManager
.def SherpaOnnxCreateSpeakerEmbeddingManager; .scl 2; .type 32; .endef
SherpaOnnxCreateSpeakerEmbeddingManager:	jmp *__imp_SherpaOnnxCreateSpeakerEmbeddingManager(%rip)
.globl SherpaOnnxCreateSpokenLanguageIdentification
.def SherpaOnnxCreateSpokenLanguageIdentification; .scl 2; .type 32; .endef
SherpaOnnxCreateSpokenLanguageIdentification:	jmp *__imp_SherpaOnnxCreateSpokenLanguageIdentification(%rip)
.globl SherpaOnnxCreateVoiceActivityDetector
.def SherpaOnnxCreateVoiceActivityDetector; .scl 2; .type 32; .endef
SherpaOnnxCreateVoiceActivityDetector:	jmp *__imp_SherpaOnnxCreateVoiceActivityDetector(%rip)
.globl SherpaOnnxDecodeKeywordStream
.def SherpaOnnxDecodeKeywordStream; .scl 2; .type 32; .endef
SherpaOnnxDecodeKeywordStream:	jmp *__imp_SherpaOnnxDecodeKeywordStream(%rip)
.globl SherpaOnnxDecodeMultipleOfflineStreams
.def SherpaOnnxDecodeMultipleOfflineStreams; .scl 2; .type 32; .endef
SherpaOnnxDecodeMultipleOfflineStreams:	jmp *__imp_SherpaOnnxDecodeMultipleOfflineStreams(%rip)
.globl SherpaOnnxDecodeMultipleOnlineStreams
.def SherpaOnnxDecodeMultipleOnlineStreams; .scl 2; .type 32; .endef
SherpaOnnxDecodeMultipleOnlineStreams:	jmp *__imp_SherpaOnnxDecodeMultipleOnlineStreams(%rip)
.globl SherpaOnnxDecodeOfflineStream
.def SherpaOnnxDecodeOfflineStream; .scl 2; .type 32; .endef
SherpaOnnxDecodeOfflineStream:	jmp *__imp_SherpaOnnxDecodeOfflineStream(%rip)
.globl SherpaOnnxDecodeOnlineStream
.def SherpaOnnxDecodeOnlineStream; .scl 2; .type 32; .endef
SherpaOnnxDecodeOnlineStream:	jmp *__imp_SherpaOnnxDecodeOnlineStream(%rip)
.globl SherpaOnnxDestroyAudioTagging
.def SherpaOnnxDestroyAudioTagging; .scl 2; .type 32; .endef
SherpaOnnxDestroyAudioTagging:	jmp *__imp_SherpaOnnxDestroyAudioTagging(%rip)
.globl SherpaOnnxDestroyCircularBuffer
.def SherpaOnnxDestroyCircularBuffer; .scl 2; .type 32; .endef
SherpaOnnxDestroyCircularBuffer:	jmp *__imp_SherpaOnnxDestroyCircularBuffer(%rip)
.globl SherpaOnnxDestroyDenoisedAudio
.def SherpaOnnxDestroyDenoisedAudio; .scl 2; .type 32; .endef
SherpaOnnxDestroyDenoisedAudio:	jmp *__imp_SherpaOnnxDestroyDenoisedAudio(%rip)
.globl SherpaOnnxDestroyKeywordResult
.def SherpaOnnxDestroyKeywordResult; .scl 2; .type 32; .endef
SherpaOnnxDestroyKeywordResult:	jmp *__imp_SherpaOnnxDestroyKeywordResult(%rip)
.globl SherpaOnnxDestroyKeywordSpotter
.def SherpaOnnxDestroyKeywordSpotter; .scl 2; .type 32; .endef
SherpaOnnxDestroyKeywordSpotter:	jmp *__imp_SherpaOnnxDestroyKeywordSpotter(%rip)
.globl SherpaOnnxDestroyOfflinePunctuation
.def SherpaOnnxDestroyOfflinePunctuation; .scl 2; .type 32; .endef
SherpaOnnxDestroyOfflinePunctuation:	jmp *__imp_SherpaOnnxDestroyOfflinePunctuation(%rip)
.globl SherpaOnnxDestroyOfflineRecognizer
.def SherpaOnnxDestroyOfflineRecognizer; .scl 2; .type 32; .endef
SherpaOnnxDestroyOfflineRecognizer:	jmp *__imp_SherpaOnnxDestroyOfflineRecognizer(%rip)
.globl SherpaOnnxDestroyOfflineRecognizerResult
.def SherpaOnnxDestroyOfflineRecognizerResult; .scl 2; .type 32; .endef
SherpaOnnxDestroyOfflineRecognizerResult:	jmp *__imp_SherpaOnnxDestroyOfflineRecognizerResult(%rip)
.globl SherpaOnnxDestroyOfflineSourceSeparation
.def SherpaOnnxDestroyOfflineSourceSeparation; .scl 2; .type 32; .endef
SherpaOnnxDestroyOfflineSourceSeparation:	jmp *__imp_SherpaOnnxDestroyOfflineSourceSeparation(%rip)
.globl SherpaOnnxDestroyOfflineSpeakerDiarization
.def SherpaOnnxDestroyOfflineSpeakerDiarization; .scl 2; .type 32; .endef
SherpaOnnxDestroyOfflineSpeakerDiarization:	jmp *__imp_SherpaOnnxDestroyOfflineSpeakerDiarization(%rip)
.globl SherpaOnnxDestroyOfflineSpeechDenoiser
.def SherpaOnnxDestroyOfflineSpeechDenoiser; .scl 2; .type 32; .endef
SherpaOnnxDestroyOfflineSpeechDenoiser:	jmp *__imp_SherpaOnnxDestroyOfflineSpeechDenoiser(%rip)
.globl SherpaOnnxDestroyOfflineStream
.def SherpaOnnxDestroyOfflineStream; .scl 2; .type 32; .endef
SherpaOnnxDestroyOfflineStream:	jmp *__imp_SherpaOnnxDestroyOfflineStream(%rip)
.globl SherpaOnnxDestroyOfflineTts
.def SherpaOnnxDestroyOfflineTts; .scl 2; .type 32; .endef
SherpaOnnxDestroyOfflineTts:	jmp *__imp_SherpaOnnxDestroyOfflineTts(%rip)
.globl SherpaOnnxDestroyOfflineTtsGeneratedAudio
.def SherpaOnnxDestroyOfflineTtsGeneratedAudio; .scl 2; .type 32; .endef
SherpaOnnxDestroyOfflineTtsGeneratedAudio:	jmp *__imp_SherpaOnnxDestroyOfflineTtsGeneratedAudio(%rip)
.globl SherpaOnnxDestroyOnlinePunctuation
.def SherpaOnnxDestroyOnlinePunctuation; .scl 2; .type 32; .endef
SherpaOnnxDestroyOnlinePunctuation:	jmp *__imp_SherpaOnnxDestroyOnlinePunctuation(%rip)
.globl SherpaOnnxDestroyOnlineRecognizer
.def SherpaOnnxDestroyOnlineRecognizer; .scl 2; .type 32; .endef
SherpaOnnxDestroyOnlineRecognizer:	jmp *__imp_SherpaOnnxDestroyOnlineRecognizer(%rip)
.globl SherpaOnnxDestroyOnlineRecognizerResult
.def SherpaOnnxDestroyOnlineRecognizerResult; .scl 2; .type 32; .endef
SherpaOnnxDestroyOnlineRecognizerResult:	jmp *__imp_SherpaOnnxDestroyOnlineRecognizerResult(%rip)
.globl SherpaOnnxDestroyOnlineSpeechDenoiser
.def SherpaOnnxDestroyOnlineSpeechDenoiser; .scl 2; .type 32; .endef
SherpaOnnxDestroyOnlineSpeechDenoiser:	jmp *__imp_SherpaOnnxDestroyOnlineSpeechDenoiser(%rip)
.globl SherpaOnnxDestroyOnlineStream
.def SherpaOnnxDestroyOnlineStream; .scl 2; .type 32; .endef
SherpaOnnxDestroyOnlineStream:	jmp *__imp_SherpaOnnxDestroyOnlineStream(%rip)
.globl SherpaOnnxDestroySourceSeparationOutput
.def SherpaOnnxDestroySourceSeparationOutput; .scl 2; .type 32; .endef
SherpaOnnxDestroySourceSeparationOutput:	jmp *__imp_SherpaOnnxDestroySourceSeparationOutput(%rip)
.globl SherpaOnnxDestroySpeakerEmbeddingExtractor
.def SherpaOnnxDestroySpeakerEmbeddingExtractor; .scl 2; .type 32; .endef
SherpaOnnxDestroySpeakerEmbeddingExtractor:	jmp *__imp_SherpaOnnxDestroySpeakerEmbeddingExtractor(%rip)
.globl SherpaOnnxDestroySpeakerEmbeddingManager
.def SherpaOnnxDestroySpeakerEmbeddingManager; .scl 2; .type 32; .endef
SherpaOnnxDestroySpeakerEmbeddingManager:	jmp *__imp_SherpaOnnxDestroySpeakerEmbeddingManager(%rip)
.globl SherpaOnnxDestroySpeechSegment
.def SherpaOnnxDestroySpeechSegment; .scl 2; .type 32; .endef
SherpaOnnxDestroySpeechSegment:	jmp *__imp_SherpaOnnxDestroySpeechSegment(%rip)
.globl SherpaOnnxDestroySpokenLanguageIdentification
.def SherpaOnnxDestroySpokenLanguageIdentification; .scl 2; .type 32; .endef
SherpaOnnxDestroySpokenLanguageIdentification:	jmp *__imp_SherpaOnnxDestroySpokenLanguageIdentification(%rip)
.globl SherpaOnnxDestroySpokenLanguageIdentificationResult
.def SherpaOnnxDestroySpokenLanguageIdentificationResult; .scl 2; .type 32; .endef
SherpaOnnxDestroySpokenLanguageIdentificationResult:	jmp *__imp_SherpaOnnxDestroySpokenLanguageIdentificationResult(%rip)
.globl SherpaOnnxDestroyVoiceActivityDetector
.def SherpaOnnxDestroyVoiceActivityDetector; .scl 2; .type 32; .endef
SherpaOnnxDestroyVoiceActivityDetector:	jmp *__imp_SherpaOnnxDestroyVoiceActivityDetector(%rip)
.globl SherpaOnnxFreeMultiChannelWave
.def SherpaOnnxFreeMultiChannelWave; .scl 2; .type 32; .endef
SherpaOnnxFreeMultiChannelWave:	jmp *__imp_SherpaOnnxFreeMultiChannelWave(%rip)
.globl SherpaOnnxFreeWave
.def SherpaOnnxFreeWave; .scl 2; .type 32; .endef
SherpaOnnxFreeWave:	jmp *__imp_SherpaOnnxFreeWave(%rip)
.globl SherpaOnnxGetGitDate
.def SherpaOnnxGetGitDate; .scl 2; .type 32; .endef
SherpaOnnxGetGitDate:	jmp *__imp_SherpaOnnxGetGitDate(%rip)
.globl SherpaOnnxGetGitSha1
.def SherpaOnnxGetGitSha1; .scl 2; .type 32; .endef
SherpaOnnxGetGitSha1:	jmp *__imp_SherpaOnnxGetGitSha1(%rip)
.globl SherpaOnnxGetKeywordResult
.def SherpaOnnxGetKeywordResult; .scl 2; .type 32; .endef
SherpaOnnxGetKeywordResult:	jmp *__imp_SherpaOnnxGetKeywordResult(%rip)
.globl SherpaOnnxGetOfflineStreamResult
.def SherpaOnnxGetOfflineStreamResult; .scl 2; .type 32; .endef
SherpaOnnxGetOfflineStreamResult:	jmp *__imp_SherpaOnnxGetOfflineStreamResult(%rip)
.globl SherpaOnnxGetOnlineStreamResult
.def SherpaOnnxGetOnlineStreamResult; .scl 2; .type 32; .endef
SherpaOnnxGetOnlineStreamResult:	jmp *__imp_SherpaOnnxGetOnlineStreamResult(%rip)
.globl SherpaOnnxGetOnnxruntimeVersionStr
.def SherpaOnnxGetOnnxruntimeVersionStr; .scl 2; .type 32; .endef
SherpaOnnxGetOnnxruntimeVersionStr:	jmp *__imp_SherpaOnnxGetOnnxruntimeVersionStr(%rip)
.globl SherpaOnnxGetVersionStr
.def SherpaOnnxGetVersionStr; .scl 2; .type 32; .endef
SherpaOnnxGetVersionStr:	jmp *__imp_SherpaOnnxGetVersionStr(%rip)
.globl SherpaOnnxIsKeywordStreamReady
.def SherpaOnnxIsKeywordStreamReady; .scl 2; .type 32; .endef
SherpaOnnxIsKeywordStreamReady:	jmp *__imp_SherpaOnnxIsKeywordStreamReady(%rip)
.globl SherpaOnnxIsOnlineStreamReady
.def SherpaOnnxIsOnlineStreamReady; .scl 2; .type 32; .endef
SherpaOnnxIsOnlineStreamReady:	jmp *__imp_SherpaOnnxIsOnlineStreamReady(%rip)
.globl SherpaOnnxOfflineRecognizerSetConfig
.def SherpaOnnxOfflineRecognizerSetConfig; .scl 2; .type 32; .endef
SherpaOnnxOfflineRecognizerSetConfig:	jmp *__imp_SherpaOnnxOfflineRecognizerSetConfig(%rip)
.globl SherpaOnnxOfflineSourceSeparationProcess
.def SherpaOnnxOfflineSourceSeparationProcess; .scl 2; .type 32; .endef
SherpaOnnxOfflineSourceSeparationProcess:	jmp *__imp_SherpaOnnxOfflineSourceSeparationProcess(%rip)
.globl SherpaOnnxOfflineSpeakerDiarizationDestroyResult
.def SherpaOnnxOfflineSpeakerDiarizationDestroyResult; .scl 2; .type 32; .endef
SherpaOnnxOfflineSpeakerDiarizationDestroyResult:	jmp *__imp_SherpaOnnxOfflineSpeakerDiarizationDestroyResult(%rip)
.globl SherpaOnnxOfflineSpeakerDiarizationDestroySegment
.def SherpaOnnxOfflineSpeakerDiarizationDestroySegment; .scl 2; .type 32; .endef
SherpaOnnxOfflineSpeakerDiarizationDestroySegment:	jmp *__imp_SherpaOnnxOfflineSpeakerDiarizationDestroySegment(%rip)
.globl SherpaOnnxOfflineSpeakerDiarizationGetSampleRate
.def SherpaOnnxOfflineSpeakerDiarizationGetSampleRate; .scl 2; .type 32; .endef
SherpaOnnxOfflineSpeakerDiarizationGetSampleRate:	jmp *__imp_SherpaOnnxOfflineSpeakerDiarizationGetSampleRate(%rip)
.globl SherpaOnnxOfflineSpeakerDiarizationProcess
.def SherpaOnnxOfflineSpeakerDiarizationProcess; .scl 2; .type 32; .endef
SherpaOnnxOfflineSpeakerDiarizationProcess:	jmp *__imp_SherpaOnnxOfflineSpeakerDiarizationProcess(%rip)
.globl SherpaOnnxOfflineSpeakerDiarizationResultGetNumSegments
.def SherpaOnnxOfflineSpeakerDiarizationResultGetNumSegments; .scl 2; .type 32; .endef
SherpaOnnxOfflineSpeakerDiarizationResultGetNumSegments:	jmp *__imp_SherpaOnnxOfflineSpeakerDiarizationResultGetNumSegments(%rip)
.globl SherpaOnnxOfflineSpeakerDiarizationResultSortByStartTime
.def SherpaOnnxOfflineSpeakerDiarizationResultSortByStartTime; .scl 2; .type 32; .endef
SherpaOnnxOfflineSpeakerDiarizationResultSortByStartTime:	jmp *__imp_SherpaOnnxOfflineSpeakerDiarizationResultSortByStartTime(%rip)
.globl SherpaOnnxOfflineSpeakerDiarizationSetConfig
.def SherpaOnnxOfflineSpeakerDiarizationSetConfig; .scl 2; .type 32; .endef
SherpaOnnxOfflineSpeakerDiarizationSetConfig:	jmp *__imp_SherpaOnnxOfflineSpeakerDiarizationSetConfig(%rip)
.globl SherpaOnnxOfflineSpeechDenoiserGetSampleRate
.def SherpaOnnxOfflineSpeechDenoiserGetSampleRate; .scl 2; .type 32; .endef
SherpaOnnxOfflineSpeechDenoiserGetSampleRate:	jmp *__imp_SherpaOnnxOfflineSpeechDenoiserGetSampleRate(%rip)
.globl SherpaOnnxOfflineSpeechDenoiserRun
.def SherpaOnnxOfflineSpeechDenoiserRun; .scl 2; .type 32; .endef
SherpaOnnxOfflineSpeechDenoiserRun:	jmp *__imp_SherpaOnnxOfflineSpeechDenoiserRun(%rip)
.globl SherpaOnnxOfflineStreamGetOption
.def SherpaOnnxOfflineStreamGetOption; .scl 2; .type 32; .endef
SherpaOnnxOfflineStreamGetOption:	jmp *__imp_SherpaOnnxOfflineStreamGetOption(%rip)
.globl SherpaOnnxOfflineStreamHasOption
.def SherpaOnnxOfflineStreamHasOption; .scl 2; .type 32; .endef
SherpaOnnxOfflineStreamHasOption:	jmp *__imp_SherpaOnnxOfflineStreamHasOption(%rip)
.globl SherpaOnnxOfflineStreamSetOption
.def SherpaOnnxOfflineStreamSetOption; .scl 2; .type 32; .endef
SherpaOnnxOfflineStreamSetOption:	jmp *__imp_SherpaOnnxOfflineStreamSetOption(%rip)
.globl SherpaOnnxOfflineTtsGenerateWithConfig
.def SherpaOnnxOfflineTtsGenerateWithConfig; .scl 2; .type 32; .endef
SherpaOnnxOfflineTtsGenerateWithConfig:	jmp *__imp_SherpaOnnxOfflineTtsGenerateWithConfig(%rip)
.globl SherpaOnnxOfflineTtsNumSpeakers
.def SherpaOnnxOfflineTtsNumSpeakers; .scl 2; .type 32; .endef
SherpaOnnxOfflineTtsNumSpeakers:	jmp *__imp_SherpaOnnxOfflineTtsNumSpeakers(%rip)
.globl SherpaOnnxOfflineTtsSampleRate
.def SherpaOnnxOfflineTtsSampleRate; .scl 2; .type 32; .endef
SherpaOnnxOfflineTtsSampleRate:	jmp *__imp_SherpaOnnxOfflineTtsSampleRate(%rip)
.globl SherpaOnnxOnlinePunctuationAddPunct
.def SherpaOnnxOnlinePunctuationAddPunct; .scl 2; .type 32; .endef
SherpaOnnxOnlinePunctuationAddPunct:	jmp *__imp_SherpaOnnxOnlinePunctuationAddPunct(%rip)
.globl SherpaOnnxOnlinePunctuationFreeText
.def SherpaOnnxOnlinePunctuationFreeText; .scl 2; .type 32; .endef
SherpaOnnxOnlinePunctuationFreeText:	jmp *__imp_SherpaOnnxOnlinePunctuationFreeText(%rip)
.globl SherpaOnnxOnlineSpeechDenoiserFlush
.def SherpaOnnxOnlineSpeechDenoiserFlush; .scl 2; .type 32; .endef
SherpaOnnxOnlineSpeechDenoiserFlush:	jmp *__imp_SherpaOnnxOnlineSpeechDenoiserFlush(%rip)
.globl SherpaOnnxOnlineSpeechDenoiserGetFrameShiftInSamples
.def SherpaOnnxOnlineSpeechDenoiserGetFrameShiftInSamples; .scl 2; .type 32; .endef
SherpaOnnxOnlineSpeechDenoiserGetFrameShiftInSamples:	jmp *__imp_SherpaOnnxOnlineSpeechDenoiserGetFrameShiftInSamples(%rip)
.globl SherpaOnnxOnlineSpeechDenoiserGetSampleRate
.def SherpaOnnxOnlineSpeechDenoiserGetSampleRate; .scl 2; .type 32; .endef
SherpaOnnxOnlineSpeechDenoiserGetSampleRate:	jmp *__imp_SherpaOnnxOnlineSpeechDenoiserGetSampleRate(%rip)
.globl SherpaOnnxOnlineSpeechDenoiserReset
.def SherpaOnnxOnlineSpeechDenoiserReset; .scl 2; .type 32; .endef
SherpaOnnxOnlineSpeechDenoiserReset:	jmp *__imp_SherpaOnnxOnlineSpeechDenoiserReset(%rip)
.globl SherpaOnnxOnlineSpeechDenoiserRun
.def SherpaOnnxOnlineSpeechDenoiserRun; .scl 2; .type 32; .endef
SherpaOnnxOnlineSpeechDenoiserRun:	jmp *__imp_SherpaOnnxOnlineSpeechDenoiserRun(%rip)
.globl SherpaOnnxOnlineStreamAcceptWaveform
.def SherpaOnnxOnlineStreamAcceptWaveform; .scl 2; .type 32; .endef
SherpaOnnxOnlineStreamAcceptWaveform:	jmp *__imp_SherpaOnnxOnlineStreamAcceptWaveform(%rip)
.globl SherpaOnnxOnlineStreamGetOption
.def SherpaOnnxOnlineStreamGetOption; .scl 2; .type 32; .endef
SherpaOnnxOnlineStreamGetOption:	jmp *__imp_SherpaOnnxOnlineStreamGetOption(%rip)
.globl SherpaOnnxOnlineStreamHasOption
.def SherpaOnnxOnlineStreamHasOption; .scl 2; .type 32; .endef
SherpaOnnxOnlineStreamHasOption:	jmp *__imp_SherpaOnnxOnlineStreamHasOption(%rip)
.globl SherpaOnnxOnlineStreamInputFinished
.def SherpaOnnxOnlineStreamInputFinished; .scl 2; .type 32; .endef
SherpaOnnxOnlineStreamInputFinished:	jmp *__imp_SherpaOnnxOnlineStreamInputFinished(%rip)
.globl SherpaOnnxOnlineStreamIsEndpoint
.def SherpaOnnxOnlineStreamIsEndpoint; .scl 2; .type 32; .endef
SherpaOnnxOnlineStreamIsEndpoint:	jmp *__imp_SherpaOnnxOnlineStreamIsEndpoint(%rip)
.globl SherpaOnnxOnlineStreamReset
.def SherpaOnnxOnlineStreamReset; .scl 2; .type 32; .endef
SherpaOnnxOnlineStreamReset:	jmp *__imp_SherpaOnnxOnlineStreamReset(%rip)
.globl SherpaOnnxOnlineStreamSetOption
.def SherpaOnnxOnlineStreamSetOption; .scl 2; .type 32; .endef
SherpaOnnxOnlineStreamSetOption:	jmp *__imp_SherpaOnnxOnlineStreamSetOption(%rip)
.globl SherpaOnnxReadWave
.def SherpaOnnxReadWave; .scl 2; .type 32; .endef
SherpaOnnxReadWave:	jmp *__imp_SherpaOnnxReadWave(%rip)
.globl SherpaOnnxReadWaveMultiChannel
.def SherpaOnnxReadWaveMultiChannel; .scl 2; .type 32; .endef
SherpaOnnxReadWaveMultiChannel:	jmp *__imp_SherpaOnnxReadWaveMultiChannel(%rip)
.globl SherpaOnnxResetKeywordStream
.def SherpaOnnxResetKeywordStream; .scl 2; .type 32; .endef
SherpaOnnxResetKeywordStream:	jmp *__imp_SherpaOnnxResetKeywordStream(%rip)
.globl SherpaOnnxSpeakerEmbeddingExtractorComputeEmbedding
.def SherpaOnnxSpeakerEmbeddingExtractorComputeEmbedding; .scl 2; .type 32; .endef
SherpaOnnxSpeakerEmbeddingExtractorComputeEmbedding:	jmp *__imp_SherpaOnnxSpeakerEmbeddingExtractorComputeEmbedding(%rip)
.globl SherpaOnnxSpeakerEmbeddingExtractorCreateStream
.def SherpaOnnxSpeakerEmbeddingExtractorCreateStream; .scl 2; .type 32; .endef
SherpaOnnxSpeakerEmbeddingExtractorCreateStream:	jmp *__imp_SherpaOnnxSpeakerEmbeddingExtractorCreateStream(%rip)
.globl SherpaOnnxSpeakerEmbeddingExtractorDestroyEmbedding
.def SherpaOnnxSpeakerEmbeddingExtractorDestroyEmbedding; .scl 2; .type 32; .endef
SherpaOnnxSpeakerEmbeddingExtractorDestroyEmbedding:	jmp *__imp_SherpaOnnxSpeakerEmbeddingExtractorDestroyEmbedding(%rip)
.globl SherpaOnnxSpeakerEmbeddingExtractorDim
.def SherpaOnnxSpeakerEmbeddingExtractorDim; .scl 2; .type 32; .endef
SherpaOnnxSpeakerEmbeddingExtractorDim:	jmp *__imp_SherpaOnnxSpeakerEmbeddingExtractorDim(%rip)
.globl SherpaOnnxSpeakerEmbeddingExtractorIsReady
.def SherpaOnnxSpeakerEmbeddingExtractorIsReady; .scl 2; .type 32; .endef
SherpaOnnxSpeakerEmbeddingExtractorIsReady:	jmp *__imp_SherpaOnnxSpeakerEmbeddingExtractorIsReady(%rip)
.globl SherpaOnnxSpeakerEmbeddingManagerAdd
.def SherpaOnnxSpeakerEmbeddingManagerAdd; .scl 2; .type 32; .endef
SherpaOnnxSpeakerEmbeddingManagerAdd:	jmp *__imp_SherpaOnnxSpeakerEmbeddingManagerAdd(%rip)
.globl SherpaOnnxSpeakerEmbeddingManagerAddListFlattened
.def SherpaOnnxSpeakerEmbeddingManagerAddListFlattened; .scl 2; .type 32; .endef
SherpaOnnxSpeakerEmbeddingManagerAddListFlattened:	jmp *__imp_SherpaOnnxSpeakerEmbeddingManagerAddListFlattened(%rip)
.globl SherpaOnnxSpeakerEmbeddingManagerContains
.def SherpaOnnxSpeakerEmbeddingManagerContains; .scl 2; .type 32; .endef
SherpaOnnxSpeakerEmbeddingManagerContains:	jmp *__imp_SherpaOnnxSpeakerEmbeddingManagerContains(%rip)
.globl SherpaOnnxSpeakerEmbeddingManagerFreeAllSpeakers
.def SherpaOnnxSpeakerEmbeddingManagerFreeAllSpeakers; .scl 2; .type 32; .endef
SherpaOnnxSpeakerEmbeddingManagerFreeAllSpeakers:	jmp *__imp_SherpaOnnxSpeakerEmbeddingManagerFreeAllSpeakers(%rip)
.globl SherpaOnnxSpeakerEmbeddingManagerFreeSearch
.def SherpaOnnxSpeakerEmbeddingManagerFreeSearch; .scl 2; .type 32; .endef
SherpaOnnxSpeakerEmbeddingManagerFreeSearch:	jmp *__imp_SherpaOnnxSpeakerEmbeddingManagerFreeSearch(%rip)
.globl SherpaOnnxSpeakerEmbeddingManagerGetAllSpeakers
.def SherpaOnnxSpeakerEmbeddingManagerGetAllSpeakers; .scl 2; .type 32; .endef
SherpaOnnxSpeakerEmbeddingManagerGetAllSpeakers:	jmp *__imp_SherpaOnnxSpeakerEmbeddingManagerGetAllSpeakers(%rip)
.globl SherpaOnnxSpeakerEmbeddingManagerNumSpeakers
.def SherpaOnnxSpeakerEmbeddingManagerNumSpeakers; .scl 2; .type 32; .endef
SherpaOnnxSpeakerEmbeddingManagerNumSpeakers:	jmp *__imp_SherpaOnnxSpeakerEmbeddingManagerNumSpeakers(%rip)
.globl SherpaOnnxSpeakerEmbeddingManagerRemove
.def SherpaOnnxSpeakerEmbeddingManagerRemove; .scl 2; .type 32; .endef
SherpaOnnxSpeakerEmbeddingManagerRemove:	jmp *__imp_SherpaOnnxSpeakerEmbeddingManagerRemove(%rip)
.globl SherpaOnnxSpeakerEmbeddingManagerSearch
.def SherpaOnnxSpeakerEmbeddingManagerSearch; .scl 2; .type 32; .endef
SherpaOnnxSpeakerEmbeddingManagerSearch:	jmp *__imp_SherpaOnnxSpeakerEmbeddingManagerSearch(%rip)
.globl SherpaOnnxSpeakerEmbeddingManagerVerify
.def SherpaOnnxSpeakerEmbeddingManagerVerify; .scl 2; .type 32; .endef
SherpaOnnxSpeakerEmbeddingManagerVerify:	jmp *__imp_SherpaOnnxSpeakerEmbeddingManagerVerify(%rip)
.globl SherpaOnnxSpokenLanguageIdentificationCompute
.def SherpaOnnxSpokenLanguageIdentificationCompute; .scl 2; .type 32; .endef
SherpaOnnxSpokenLanguageIdentificationCompute:	jmp *__imp_SherpaOnnxSpokenLanguageIdentificationCompute(%rip)
.globl SherpaOnnxSpokenLanguageIdentificationCreateOfflineStream
.def SherpaOnnxSpokenLanguageIdentificationCreateOfflineStream; .scl 2; .type 32; .endef
SherpaOnnxSpokenLanguageIdentificationCreateOfflineStream:	jmp *__imp_SherpaOnnxSpokenLanguageIdentificationCreateOfflineStream(%rip)
.globl SherpaOnnxVoiceActivityDetectorAcceptWaveform
.def SherpaOnnxVoiceActivityDetectorAcceptWaveform; .scl 2; .type 32; .endef
SherpaOnnxVoiceActivityDetectorAcceptWaveform:	jmp *__imp_SherpaOnnxVoiceActivityDetectorAcceptWaveform(%rip)
.globl SherpaOnnxVoiceActivityDetectorClear
.def SherpaOnnxVoiceActivityDetectorClear; .scl 2; .type 32; .endef
SherpaOnnxVoiceActivityDetectorClear:	jmp *__imp_SherpaOnnxVoiceActivityDetectorClear(%rip)
.globl SherpaOnnxVoiceActivityDetectorDetected
.def SherpaOnnxVoiceActivityDetectorDetected; .scl 2; .type 32; .endef
SherpaOnnxVoiceActivityDetectorDetected:	jmp *__imp_SherpaOnnxVoiceActivityDetectorDetected(%rip)
.globl SherpaOnnxVoiceActivityDetectorEmpty
.def SherpaOnnxVoiceActivityDetectorEmpty; .scl 2; .type 32; .endef
SherpaOnnxVoiceActivityDetectorEmpty:	jmp *__imp_SherpaOnnxVoiceActivityDetectorEmpty(%rip)
.globl SherpaOnnxVoiceActivityDetectorFlush
.def SherpaOnnxVoiceActivityDetectorFlush; .scl 2; .type 32; .endef
SherpaOnnxVoiceActivityDetectorFlush:	jmp *__imp_SherpaOnnxVoiceActivityDetectorFlush(%rip)
.globl SherpaOnnxVoiceActivityDetectorFront
.def SherpaOnnxVoiceActivityDetectorFront; .scl 2; .type 32; .endef
SherpaOnnxVoiceActivityDetectorFront:	jmp *__imp_SherpaOnnxVoiceActivityDetectorFront(%rip)
.globl SherpaOnnxVoiceActivityDetectorPop
.def SherpaOnnxVoiceActivityDetectorPop; .scl 2; .type 32; .endef
SherpaOnnxVoiceActivityDetectorPop:	jmp *__imp_SherpaOnnxVoiceActivityDetectorPop(%rip)
.globl SherpaOnnxVoiceActivityDetectorReset
.def SherpaOnnxVoiceActivityDetectorReset; .scl 2; .type 32; .endef
SherpaOnnxVoiceActivityDetectorReset:	jmp *__imp_SherpaOnnxVoiceActivityDetectorReset(%rip)
.globl SherpaOnnxWaveFileSize
.def SherpaOnnxWaveFileSize; .scl 2; .type 32; .endef
SherpaOnnxWaveFileSize:	jmp *__imp_SherpaOnnxWaveFileSize(%rip)
.globl SherpaOnnxWriteWave
.def SherpaOnnxWriteWave; .scl 2; .type 32; .endef
SherpaOnnxWriteWave:	jmp *__imp_SherpaOnnxWriteWave(%rip)
.globl SherpaOnnxWriteWaveMultiChannel
.def SherpaOnnxWriteWaveMultiChannel; .scl 2; .type 32; .endef
SherpaOnnxWriteWaveMultiChannel:	jmp *__imp_SherpaOnnxWriteWaveMultiChannel(%rip)
.globl SherpaOnnxWriteWaveToBuffer
.def SherpaOnnxWriteWaveToBuffer; .scl 2; .type 32; .endef
SherpaOnnxWriteWaveToBuffer:	jmp *__imp_SherpaOnnxWriteWaveToBuffer(%rip)
