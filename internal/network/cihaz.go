package network

// cihaz.go — aynı hesabın birden çok cihazda açık olduğu durum için bağlantı
// yardımcıları.
//
// AND'de Peer ID kimlik anahtarından türer: aynı hesapla açık bilgisayar ve
// telefon ağda aynı eştir. Öteki düğümlerin o eşe her bağlantısı başka bir
// cihaza gidebilir; host.NewStream ise bunlardan yalnızca birini (libp2p'nin
// en iyi saydığını) kullanır. Bir mesajın her cihaza, bir dosyanın onu kabul
// eden cihaza ulaşması için çağıran bağlantıyı kendisi seçer.

import (
	"context"
	"errors"
	"time"

	libp2pnet "github.com/libp2p/go-libp2p/core/network"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/libp2p/go-libp2p/core/protocol"
	msmux "github.com/multiformats/go-multistream"
)

// akisAcmaSuresi, bir bağlantıda protokol el sıkışmasının en uzun süresidir.
const akisAcmaSuresi = 30 * time.Second

// AcikBaglantilar, p'ye şu an açık bağlantılardır. sinirliDahil false ise
// röle üzerinden kurulan sınırlı bağlantılar dışarıda kalır.
func (n *Node) AcikBaglantilar(p peer.ID, sinirliDahil bool) []libp2pnet.Conn {
	var acik []libp2pnet.Conn
	for _, c := range n.Host.Network().ConnsToPeer(p) {
		if c.IsClosed() || (!sinirliDahil && c.Stat().Limited) {
			continue
		}
		acik = append(acik, c)
	}
	return acik
}

// BaglantidanAkisAc, c üzerinde proto için bir akış açar ve protokolü el
// sıkışmayla seçer. Sınırlı bir bağlantıda ctx'in buna izin vermesi
// (network.WithAllowLimitedConn) gerekir. Uç proto'yu bilmiyorsa dönen
// hatada ProtokolDesteklenmiyor true'dur. Akışın son tarihi el sıkışma için
// ayarlanmıştır; çağıran kendi son tarihini koyar.
func BaglantidanAkisAc(ctx context.Context, c libp2pnet.Conn, proto protocol.ID) (libp2pnet.Stream, error) {
	s, err := c.NewStream(ctx)
	if err != nil {
		return nil, err
	}
	son := time.Now().Add(akisAcmaSuresi)
	if d, ok := ctx.Deadline(); ok && d.Before(son) {
		son = d
	}
	_ = s.SetDeadline(son)
	if err := msmux.SelectProtoOrFail(proto, s); err != nil {
		_ = s.Reset()
		return nil, err
	}
	if err := s.SetProtocol(proto); err != nil {
		_ = s.Reset()
		return nil, err
	}
	return s, nil
}

// ProtokolDesteklenmiyor, err'in BaglantidanAkisAc'ın "uç bu protokolü
// bilmiyor" hatası olduğudur.
func ProtokolDesteklenmiyor(err error) bool {
	return errors.Is(err, msmux.ErrNotSupported[protocol.ID]{})
}
