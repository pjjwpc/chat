package rtc

import (
	"context"
	"fmt"
	"strings"
	"time"

	lksdk "github.com/livekit/server-sdk-go"

	"github.com/livekit/protocol/auth"
	"github.com/livekit/protocol/livekit"
)

func NewLiveKit(key, secret, url, ingressRTMPBase, egressRTMPBase, playbackRTMPBase string) *LiveKit {
	return &LiveKit{
		token:            auth.NewAccessToken(key, secret),
		url:              url,
		ingressRTMPBase:  strings.TrimRight(ingressRTMPBase, "/"),
		egressRTMPBase:   strings.TrimRight(egressRTMPBase, "/"),
		playbackRTMPBase: strings.TrimRight(playbackRTMPBase, "/"),
		ingressClient:    lksdk.NewIngressClient(url, key, secret),
		egressClient:     lksdk.NewEgressClient(url, key, secret),
	}
}

type LiveKit struct {
	token            *auth.AccessToken
	url              string
	ingressRTMPBase  string
	egressRTMPBase   string
	playbackRTMPBase string
	ingressClient    *lksdk.IngressClient
	egressClient     *lksdk.EgressClient
}

func (l *LiveKit) GetLiveKitURL() string {
	return l.url
}

func (l *LiveKit) BuildEgressStreamURL(streamKey string) string {
	if l.egressRTMPBase == "" || streamKey == "" {
		return ""
	}
	return fmt.Sprintf("%s/%s", l.egressRTMPBase, streamKey)
}

func (l *LiveKit) BuildPlaybackURL(streamKey string) string {
	if l.playbackRTMPBase == "" || streamKey == "" {
		return ""
	}
	return fmt.Sprintf("%s/%s", l.playbackRTMPBase, streamKey)
}

func (l *LiveKit) GetIngressRTMPBase() string {
	return l.ingressRTMPBase
}

func (l *LiveKit) GetLiveKitToken(room string, identity string) (string, error) {
	grant := &auth.VideoGrant{
		RoomJoin: true,
		Room:     room,
	}
	return l.token.AddGrant(grant).SetIdentity(identity).SetValidFor(time.Hour).ToJWT()
}

// CreateIngress 为指定参与者创建 RTMP Ingress，返回推流地址和 streamKey。
func (l *LiveKit) CreateIngress(ctx context.Context, roomName, participantIdentity, participantName string) (*livekit.IngressInfo, error) {
	req := &livekit.CreateIngressRequest{
		InputType:           livekit.IngressInput_RTMP_INPUT,
		Name:                participantIdentity,
		RoomName:            roomName,
		ParticipantIdentity: participantIdentity,
		ParticipantName:     participantName,
	}
	return l.ingressClient.CreateIngress(ctx, req)
}

// StartRtmpEgress 将房间内某参与者的流以 RTMP 推送到指定地址。
func (l *LiveKit) StartRtmpEgress(ctx context.Context, roomName, streamUrl string) (*livekit.EgressInfo, error) {
	req := &livekit.RoomCompositeEgressRequest{
		RoomName:  roomName,
		Layout:    "speaker",
		AudioOnly: false,
		Output: &livekit.RoomCompositeEgressRequest_Stream{
			Stream: &livekit.StreamOutput{
				Protocol: livekit.StreamProtocol_RTMP,
				Urls:     []string{streamUrl},
			},
		},
	}
	return l.egressClient.StartRoomCompositeEgress(ctx, req)
}

func (l *LiveKit) StartParticipantRtmpEgress(ctx context.Context, roomName, participantIdentity, streamUrl string) (*livekit.EgressInfo, error) {
	req := &livekit.ParticipantEgressRequest{
		RoomName: roomName,
		Identity: participantIdentity,
		StreamOutputs: []*livekit.StreamOutput{{
			Protocol: livekit.StreamProtocol_RTMP,
			Urls:     []string{streamUrl},
		}},
	}
	return l.egressClient.StartParticipantEgress(ctx, req)
}
