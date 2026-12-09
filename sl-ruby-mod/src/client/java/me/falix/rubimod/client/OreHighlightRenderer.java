package me.falix.rubimod.client;

import com.mojang.blaze3d.systems.RenderSystem;
import com.mojang.blaze3d.vertex.BufferBuilder;
import com.mojang.blaze3d.vertex.BufferUploader;
import com.mojang.blaze3d.vertex.DefaultVertexFormat;
import com.mojang.blaze3d.vertex.MeshData;
import com.mojang.blaze3d.vertex.Tesselator;
import com.mojang.blaze3d.vertex.VertexFormat;
import me.falix.rubimod.block.ModBlocks;
import me.falix.rubimod.network.OreHighlightPayload;
import net.fabricmc.fabric.api.client.networking.v1.ClientPlayNetworking;
import net.fabricmc.fabric.api.client.rendering.v1.WorldRenderContext;
import net.fabricmc.fabric.api.client.rendering.v1.WorldRenderEvents;
import net.fabricmc.fabric.api.tag.convention.v2.ConventionalBlockTags;
import net.minecraft.client.Minecraft;
import net.minecraft.client.multiplayer.ClientLevel;
import net.minecraft.client.renderer.GameRenderer;
import net.minecraft.core.BlockPos;
import net.minecraft.world.level.block.state.BlockState;
import net.minecraft.world.phys.Vec3;
import org.joml.Matrix4f;
import org.joml.Matrix4fStack;

import java.util.ArrayList;
import java.util.List;

/**
 * Draws the Ruby Pickaxe's ore highlights: a coloured outline and a faint
 * fill around each ore, visible through walls, fading out at the end.
 * An outline disappears early if its ore is mined.
 */
public final class OreHighlightRenderer {

    private static final int FADE_TICKS = 20;
    private static final float FILL_ALPHA = 0.18f;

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
        WorldRenderEvents.LAST.register(OreHighlightRenderer::render);
    }

    private static void render(WorldRenderContext context) {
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

        Vec3 cam = context.camera().getPosition();
        // positionMatrix() holds the camera rotation; the model-view is reset so it is not applied twice.
        Matrix4f matrix = new Matrix4f(context.positionMatrix()).translate((float) -cam.x, (float) -cam.y, (float) -cam.z);
        Matrix4fStack modelView = RenderSystem.getModelViewStack();
        modelView.pushMatrix();
        modelView.identity();
        RenderSystem.applyModelViewMatrix();

        RenderSystem.disableDepthTest();
        RenderSystem.enableBlend();
        RenderSystem.defaultBlendFunc();
        RenderSystem.disableCull();
        RenderSystem.depthMask(false);
        RenderSystem.setShader(GameRenderer::getPositionColorShader);

        BufferBuilder fill = Tesselator.getInstance().begin(VertexFormat.Mode.QUADS, DefaultVertexFormat.POSITION_COLOR);
        int drawn = 0;
        for (BlockPos pos : positions) {
            BlockState state = level.getBlockState(pos);
            if (!state.is(ConventionalBlockTags.ORES)) {
                continue; // mined since the ping
            }
            int rgb = colorFor(state);
            addFill(fill, matrix, pos, rgb, FILL_ALPHA * fade);
            drawn++;
        }
        draw(fill);

        if (drawn > 0) {
            RenderSystem.lineWidth(2.0f);
            BufferBuilder lines = Tesselator.getInstance().begin(VertexFormat.Mode.DEBUG_LINES, DefaultVertexFormat.POSITION_COLOR);
            for (BlockPos pos : positions) {
                BlockState state = level.getBlockState(pos);
                if (state.is(ConventionalBlockTags.ORES)) {
                    addOutline(lines, matrix, pos, colorFor(state), 0.9f * fade);
                }
            }
            draw(lines);
            RenderSystem.lineWidth(1.0f);
        }

        RenderSystem.depthMask(true);
        RenderSystem.enableCull();
        RenderSystem.disableBlend();
        RenderSystem.enableDepthTest();
        modelView.popMatrix();
        RenderSystem.applyModelViewMatrix();
    }

    private static void draw(BufferBuilder buffer) {
        MeshData mesh = buffer.build();
        if (mesh != null) {
            BufferUploader.drawWithShader(mesh);
        }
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

    private static void addFill(BufferBuilder b, Matrix4f m, BlockPos pos, int rgb, float alpha) {
        float x0 = pos.getX() + 0.01f, y0 = pos.getY() + 0.01f, z0 = pos.getZ() + 0.01f;
        float x1 = pos.getX() + 0.99f, y1 = pos.getY() + 0.99f, z1 = pos.getZ() + 0.99f;
        float r = ((rgb >> 16) & 0xFF) / 255f, g = ((rgb >> 8) & 0xFF) / 255f, bl = (rgb & 0xFF) / 255f;
        // bottom, top, north, south, west, east
        quad(b, m, x0, y0, z0, x1, y0, z0, x1, y0, z1, x0, y0, z1, r, g, bl, alpha);
        quad(b, m, x0, y1, z0, x0, y1, z1, x1, y1, z1, x1, y1, z0, r, g, bl, alpha);
        quad(b, m, x0, y0, z0, x0, y1, z0, x1, y1, z0, x1, y0, z0, r, g, bl, alpha);
        quad(b, m, x0, y0, z1, x1, y0, z1, x1, y1, z1, x0, y1, z1, r, g, bl, alpha);
        quad(b, m, x0, y0, z0, x0, y0, z1, x0, y1, z1, x0, y1, z0, r, g, bl, alpha);
        quad(b, m, x1, y0, z0, x1, y1, z0, x1, y1, z1, x1, y0, z1, r, g, bl, alpha);
    }

    private static void quad(BufferBuilder b, Matrix4f m,
                             float ax, float ay, float az, float bx, float by, float bz,
                             float cx, float cy, float cz, float dx, float dy, float dz,
                             float r, float g, float bl, float a) {
        b.addVertex(m, ax, ay, az).setColor(r, g, bl, a);
        b.addVertex(m, bx, by, bz).setColor(r, g, bl, a);
        b.addVertex(m, cx, cy, cz).setColor(r, g, bl, a);
        b.addVertex(m, dx, dy, dz).setColor(r, g, bl, a);
    }

    private static void addOutline(BufferBuilder b, Matrix4f m, BlockPos pos, int rgb, float alpha) {
        float x0 = pos.getX(), y0 = pos.getY(), z0 = pos.getZ();
        float x1 = x0 + 1, y1 = y0 + 1, z1 = z0 + 1;
        float r = ((rgb >> 16) & 0xFF) / 255f, g = ((rgb >> 8) & 0xFF) / 255f, bl = (rgb & 0xFF) / 255f;
        float[][] edges = {
                {x0, y0, z0, x1, y0, z0}, {x0, y0, z1, x1, y0, z1}, {x0, y1, z0, x1, y1, z0}, {x0, y1, z1, x1, y1, z1},
                {x0, y0, z0, x0, y1, z0}, {x1, y0, z0, x1, y1, z0}, {x0, y0, z1, x0, y1, z1}, {x1, y0, z1, x1, y1, z1},
                {x0, y0, z0, x0, y0, z1}, {x1, y0, z0, x1, y0, z1}, {x0, y1, z0, x0, y1, z1}, {x1, y1, z0, x1, y1, z1},
        };
        for (float[] e : edges) {
            b.addVertex(m, e[0], e[1], e[2]).setColor(r, g, bl, alpha);
            b.addVertex(m, e[3], e[4], e[5]).setColor(r, g, bl, alpha);
        }
    }
}
