package me.falix.rubimod.item.tools;

import me.falix.rubimod.item.charge.RubyCharge;
import me.falix.rubimod.item.charge.RubyChargeable;
import me.falix.rubimod.network.OreHighlightPayload;
import me.falix.rubimod.sound.ModSounds;
import net.fabricmc.fabric.api.networking.v1.ServerPlayNetworking;
import net.fabricmc.fabric.api.tag.convention.v2.ConventionalBlockTags;
import net.minecraft.core.BlockPos;
import net.minecraft.network.chat.Component;
import net.minecraft.server.level.ServerPlayer;
import net.minecraft.sounds.SoundSource;
import net.minecraft.world.InteractionHand;
import net.minecraft.world.InteractionResultHolder;
import net.minecraft.world.entity.player.Player;
import net.minecraft.world.item.ItemStack;
import net.minecraft.world.item.PickaxeItem;
import net.minecraft.world.item.Tier;
import net.minecraft.world.item.TooltipFlag;
import net.minecraft.world.level.Level;
import net.minecraft.world.level.block.state.BlockState;

import java.util.ArrayList;
import java.util.Comparator;
import java.util.List;

/**
 * Charged abilities:
 * <ul>
 *   <li><b>Vein mining</b> (automatic): breaking an ore also breaks connected ores of the same type.</li>
 *   <li><b>Ore resonance</b> (right-click): ores nearby are outlined through walls for a few seconds,
 *       coloured by ore type (only the user of the pickaxe sees them).</li>
 * </ul>
 */
public class RubyPickaxeItem extends PickaxeItem implements RubyChargeable, RubyBreakAbility {

    // ---- Tuning (proposed values; adjust freely) ----
    public static final int PING_COST = 100;
    public static final int PING_RADIUS = 16;
    public static final int PING_COOLDOWN_TICKS = 40;
    public static final int PING_MAX_ORES = 256;
    public static final int HIGHLIGHT_TICKS = 200;

    public RubyPickaxeItem(Tier tier, Properties properties) {
        super(tier, properties);
    }

    @Override
    public void onBlockBroken(ItemStack stack, ServerPlayer player, Level level, BlockPos pos, BlockState state) {
        if (state.is(ConventionalBlockTags.ORES)
                && RubyCharge.get(stack, level) >= RubyAbilities.VEIN_COST_PER_BLOCK) {
            List<BlockPos> vein = RubyAbilities.connected(level, pos, s -> s.is(state.getBlock()), RubyAbilities.VEIN_MAX_BLOCKS);
            RubyAbilities.breakBlocks(player, stack, vein, RubyAbilities.VEIN_COST_PER_BLOCK);
        }
    }

    @Override
    public InteractionResultHolder<ItemStack> use(Level level, Player player, InteractionHand hand) {
        ItemStack stack = player.getItemInHand(hand);
        if (RubyCharge.get(stack, level) < PING_COST) {
            if (player instanceof ServerPlayer serverPlayer) {
                RubyAbilities.notEnoughCharge(serverPlayer, PING_COST);
            }
            return InteractionResultHolder.fail(stack);
        }
        if (player instanceof ServerPlayer serverPlayer) {
            RubyCharge.trySpend(stack, level, PING_COST);
            ping(serverPlayer);
            player.getCooldowns().addCooldown(this, PING_COOLDOWN_TICKS);
        }
        return InteractionResultHolder.sidedSuccess(stack, level.isClientSide());
    }

    private static void ping(ServerPlayer player) {
        BlockPos origin = player.blockPosition();
        Level level = player.level();
        List<BlockPos> ores = new ArrayList<>();
        for (BlockPos pos : BlockPos.betweenClosed(origin.offset(-PING_RADIUS, -PING_RADIUS, -PING_RADIUS),
                origin.offset(PING_RADIUS, PING_RADIUS, PING_RADIUS))) {
            if (pos.distSqr(origin) <= PING_RADIUS * PING_RADIUS && level.getBlockState(pos).is(ConventionalBlockTags.ORES)) {
                ores.add(pos.immutable());
            }
        }
        ores.sort(Comparator.comparingDouble(pos -> pos.distSqr(origin)));
        if (ores.size() > PING_MAX_ORES) {
            ores = new ArrayList<>(ores.subList(0, PING_MAX_ORES));
        }

        ServerPlayNetworking.send(player, new OreHighlightPayload(ores, HIGHLIGHT_TICKS));
        player.displayClientMessage(Component.translatable("message.rubi-mod.ore_ping", ores.size(), PING_RADIUS), true);
        level.playSound(null, player.getX(), player.getY(), player.getZ(),
                ModSounds.RESONANCE_SENSOR_RESONATE, SoundSource.PLAYERS, 0.8f, ores.isEmpty() ? 0.6f : 1.2f);
    }

    @Override
    public void appendHoverText(ItemStack stack, TooltipContext context, List<Component> tooltip, TooltipFlag flag) {
        super.appendHoverText(stack, context, tooltip, flag);
        RubyCharge.appendTooltip(stack, tooltip);
    }
}
