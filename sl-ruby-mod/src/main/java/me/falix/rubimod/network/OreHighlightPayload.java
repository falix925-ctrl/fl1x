package me.falix.rubimod.network;

import me.falix.rubimod.RubiMod;
import net.minecraft.core.BlockPos;
import net.minecraft.network.RegistryFriendlyByteBuf;
import net.minecraft.network.codec.ByteBufCodecs;
import net.minecraft.network.codec.StreamCodec;
import net.minecraft.network.protocol.common.custom.CustomPacketPayload;
import net.minecraft.resources.ResourceLocation;

import java.util.List;

/**
 * Server → client: ore positions found by the Ruby Pickaxe's ore resonance,
 * which the client outlines through walls for {@code durationTicks}.
 */
public record OreHighlightPayload(List<BlockPos> positions, int durationTicks) implements CustomPacketPayload {

    public static final Type<OreHighlightPayload> TYPE =
            new Type<>(ResourceLocation.fromNamespaceAndPath(RubiMod.MOD_ID, "ore_highlight"));

    public static final StreamCodec<RegistryFriendlyByteBuf, OreHighlightPayload> CODEC = StreamCodec.composite(
            BlockPos.STREAM_CODEC.apply(ByteBufCodecs.list()), OreHighlightPayload::positions,
            ByteBufCodecs.VAR_INT, OreHighlightPayload::durationTicks,
            OreHighlightPayload::new);

    @Override
    public Type<? extends CustomPacketPayload> type() {
        return TYPE;
    }
}
