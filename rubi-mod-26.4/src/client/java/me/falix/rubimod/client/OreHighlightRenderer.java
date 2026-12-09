package me.falix.rubimod.client;

import me.falix.rubimod.block.ModBlocks;
import me.falix.rubimod.network.OreHighlightPayload;
import net.fabricmc.fabric.api.client.networking.v1.ClientPlayNetworking;
import net.fabricmc.fabric.api.client.rendering.v1.level.LevelRenderEvents;
import net.fabricmc.fabric.api.client.rendering.v1.level.LevelSubmitContext;
import net.fabricmc.fabric.api.tag.convention.v2.ConventionalBlockTags;
import net.minecraft.client.Minecraft;
import net.minecraft.client.multiplayer.ClientLevel;
import net.minecraft.core.BlockPos;
import net.minecraft.gizmos.GizmoStyle;
import net.minecraft.gizmos.Gizmos;
import net.minecraft.world.level.block.state.BlockState;

import java.util.ArrayList;
import java.util.List;

/**
 * Draws the Ruby Pickaxe's ore highlights: a coloured outline and a faint
 * fill around each ore, visible through walls, fading out at the end.
 * An outline disappears early if its ore is mined.
 *
 * <p>Uses vanilla's always-on-top gizmo boxes, added each frame just before
 * the frame's gizmos are collected.
 */
public final class OreHighlightRenderer {

    private static final int FADE_TICKS = 20;
    private static final float FILL_ALPHA = 0.18f;
    private static final float LINE_ALPHA = 0.9f;
    private static final float LINE_WIDTH = 2.0f;

    private static List<BlockPos> positions = List.of();
    private static long expiresAt;

    private OreHighlightRenderer() {}

    public static void register() {
        ClientPlayNetworking.registerGlobalReceiver(OreHighlightPayload.TYPE, (payload, context) -> {
            ClientLevel level = context.client().level;
            if (level != null) {
                positions = new ArrayList<>(payload.positions());
                expiresAt = level.getGameTime() + payload.durationTicks();
            }
        });
        LevelRenderEvents.BEFORE_GIZMOS.register(OreHighlightRenderer::render);
    }

    private static void render(LevelSubmitContext context) {
        ClientLevel level = Minecraft.getInstance().level;
        if (positions.isEmpty() || level == null) {
            return;
        }
        long remaining = expiresAt - level.getGameTime();
        if (remaining <= 0) {
            positions = List.of();
            return;
        }
        float fade = Math.min(1f, remaining / (float) FADE_TICKS);

        try (Gizmos.TemporaryCollection ignored = context.levelRenderer().collectPerFrameRenderThreadGizmos()) {
            for (BlockPos pos : positions) {
                BlockState state = level.getBlockState(pos);
                if (!state.is(ConventionalBlockTags.ORES)) {
                    continue; // mined since the ping
                }
                int rgb = colorFor(state);
                GizmoStyle style = GizmoStyle.strokeAndFill(argb(rgb, LINE_ALPHA * fade), LINE_WIDTH, argb(rgb, FILL_ALPHA * fade));
                Gizmos.cuboid(pos, style).setAlwaysOnTop();
            }
        }
    }

    private static int argb(int rgb, float alpha) {
        return (Math.round(Math.clamp(alpha, 0f, 1f) * 255f) << 24) | (rgb & 0xFFFFFF);
    }

    /** Outline colour by ore type (conventional tags), so modded ores get colours too. */
    private static int colorFor(BlockState state) {
        if (state.is(ModBlocks.RUBY_ORE) || state.is(ModBlocks.DEEPSLATE_RUBY_ORE)) return 0xE0123D;
        if (state.is(ConventionalBlockTags.DIAMOND_ORES)) return 0x4AEDD9;
        if (state.is(ConventionalBlockTags.EMERALD_ORES)) return 0x17DD62;
        if (state.is(ConventionalBlockTags.GOLD_ORES)) return 0xFCEE4B;
        if (state.is(ConventionalBlockTags.IRON_ORES)) return 0xD8AF93;
        if (state.is(ConventionalBlockTags.COPPER_ORES)) return 0xE77C56;
        if (state.is(ConventionalBlockTags.REDSTONE_ORES)) return 0xFF2A1A;
        if (state.is(ConventionalBlockTags.LAPIS_ORES)) return 0x345EC3;
        if (state.is(ConventionalBlockTags.COAL_ORES)) return 0x3A3A3A;
        if (state.is(ConventionalBlockTags.QUARTZ_ORES)) return 0xEDE6DF;
        if (state.is(ConventionalBlockTags.NETHERITE_SCRAP_ORES)) return 0x8B5A4A;
        return 0xFFFFFF;
    }
}
